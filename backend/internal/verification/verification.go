package verification

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	StatusRegisteredResident        = "verified_registered_resident"
	StatusUnregisteredResident      = "verified_unregistered_resident"
	StatusRegisteredNonResident     = "verified_registered_non_resident"
	StatusUnregisteredNonResident   = "verified_unregistered_non_resident"
	SubmissionStatusPending         = "pending"
	SubmissionStatusApproved        = "approved"
	SubmissionStatusRejected        = "rejected"
	reviewerRole                    = "kia.diy"
	maxFullNameLength               = 200
	maxReviewNoteLength             = 2000
	defaultVerificationListPageSize = 50
	maxVerificationListPageSize     = 100
)

var (
	ErrInvalidInput   = errors.New("verification input is invalid")
	ErrForbidden      = errors.New("verification action is not permitted")
	ErrNotFound       = errors.New("verification data was not found")
	ErrConflict       = errors.New("verification data conflicts with an existing record")
	ErrAlreadyPending = errors.New("a verification submission is already pending")
	ErrNotPending     = errors.New("verification submission is not pending")
)

type Service struct {
	Pool  *pgxpool.Pool
	Store DocumentStore
	Now   func() time.Time
}

type SubmitInput struct {
	UserID               string
	NIK                  string
	FullName             string
	PhoneNumber          string
	ResidenceVillageCode string
	KTP                  []byte
}

type Submission struct {
	ID                     string     `json:"id"`
	UserID                 string     `json:"user_id"`
	NIK                    string     `json:"nik"`
	FullName               string     `json:"full_name"`
	PhoneNumber            string     `json:"phone_number"`
	ResidenceVillageCode   string     `json:"residence_village_code,omitempty"`
	ResidenceVillageName   string     `json:"residence_village_name,omitempty"`
	Status                 string     `json:"status"`
	ResultStatus           string     `json:"result_status,omitempty"`
	ReviewNote             string     `json:"review_note,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	ReviewedAt             *time.Time `json:"reviewed_at,omitempty"`
	UserEmail              string     `json:"user_email,omitempty"`
	UserVerificationStatus string     `json:"user_verification_status,omitempty"`
	KTPAvailable           bool       `json:"ktp_available"`
}

type ReviewDecision struct {
	Decision        string
	DTSENRegistered bool
	DIYResident     bool
	Note            string
}

type ReviewResult struct {
	SubmissionID       string `json:"id"`
	Status             string `json:"status"`
	VerificationStatus string `json:"verification_status,omitempty"`
}

func NormalizeNIK(raw string) (string, bool) {
	var value strings.Builder
	for _, char := range strings.TrimSpace(raw) {
		switch {
		case char >= '0' && char <= '9':
			value.WriteRune(char)
		case char == ' ' || char == '-' || char == '.' || char == '\t':
			// Separators are ignored before validating the 16 digits.
		default:
			return "", false
		}
	}
	nik := value.String()
	if len(nik) != 16 {
		return "", false
	}
	return nik, true
}

// NormalizePhone accepts Indonesian mobile formats (08.., 628.., +628..) and
// stores a single canonical +62 form.
func NormalizePhone(raw string) (string, bool) {
	var value strings.Builder
	for _, char := range strings.TrimSpace(raw) {
		switch {
		case char >= '0' && char <= '9':
			value.WriteRune(char)
		case char == '+' && value.Len() == 0:
			value.WriteRune(char)
		case char == ' ' || char == '-' || char == '.' || char == '(' || char == ')' || char == '\t':
			// Formatting characters are ignored.
		default:
			return "", false
		}
	}
	phone := value.String()
	switch {
	case strings.HasPrefix(phone, "+62"):
		phone = phone[3:]
	case strings.HasPrefix(phone, "62"):
		phone = phone[2:]
	case strings.HasPrefix(phone, "0"):
		phone = phone[1:]
	default:
		return "", false
	}
	if len(phone) < 9 || len(phone) > 12 || phone[0] != '8' {
		return "", false
	}
	for _, char := range phone {
		if char < '0' || char > '9' {
			return "", false
		}
	}
	return "+62" + phone, true
}

// DeriveStatus maps the two verification dimensions to one of the four
// approved statuses. The reviewer supplies the dimensions; the status code is
// never accepted from the client.
func DeriveStatus(dtsenRegistered, diyResident bool) string {
	switch {
	case dtsenRegistered && diyResident:
		return StatusRegisteredResident
	case !dtsenRegistered && diyResident:
		return StatusUnregisteredResident
	case dtsenRegistered && !diyResident:
		return StatusRegisteredNonResident
	default:
		return StatusUnregisteredNonResident
	}
}

func (s *Service) Submit(ctx context.Context, input SubmitInput) (Submission, error) {
	if s == nil || s.Pool == nil || s.Store == nil {
		return Submission{}, errors.New("verification service is unavailable")
	}
	nik, ok := NormalizeNIK(input.NIK)
	if !ok {
		return Submission{}, fmt.Errorf("%w: NIK must contain 16 digits", ErrInvalidInput)
	}
	phone, ok := NormalizePhone(input.PhoneNumber)
	if !ok {
		return Submission{}, fmt.Errorf("%w: phone number is not a valid Indonesian mobile number", ErrInvalidInput)
	}
	fullName := strings.TrimSpace(input.FullName)
	if len([]rune(fullName)) < 2 || len([]rune(fullName)) > maxFullNameLength {
		return Submission{}, fmt.Errorf("%w: full name length is invalid", ErrInvalidInput)
	}
	if len(input.KTP) == 0 {
		return Submission{}, fmt.Errorf("%w: KTP document is required", ErrInvalidInput)
	}
	residenceVillageCode := strings.TrimSpace(input.ResidenceVillageCode)
	if residenceVillageCode != "" {
		var villageExists bool
		if err := s.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM wilayah WHERE kode = $1 AND level = 'DESA_KELURAHAN')`, residenceVillageCode).Scan(&villageExists); err != nil {
			return Submission{}, fmt.Errorf("validate residence village: %w", err)
		}
		if !villageExists {
			return Submission{}, fmt.Errorf("%w: residence village is invalid", ErrInvalidInput)
		}
	}

	var userType, currentStatus string
	err := s.Pool.QueryRow(ctx, `SELECT user_type, verification_status FROM users WHERE id = $1::uuid`, input.UserID).Scan(&userType, &currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, ErrForbidden
	}
	if err != nil {
		return Submission{}, fmt.Errorf("load verification user: %w", err)
	}
	if userType != "NON_ASN" {
		return Submission{}, ErrForbidden
	}
	if strings.HasPrefix(currentStatus, "verified_") {
		return Submission{}, fmt.Errorf("%w: account is already verified", ErrConflict)
	}
	if currentStatus == "pending" {
		return Submission{}, ErrAlreadyPending
	}
	var nikLinked bool
	err = s.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE nik = $1 AND id <> $2::uuid)`, nik, input.UserID).Scan(&nikLinked)
	if err != nil {
		return Submission{}, fmt.Errorf("check linked NIK: %w", err)
	}
	if nikLinked {
		return Submission{}, fmt.Errorf("%w: NIK is already linked to another account", ErrConflict)
	}

	key, mediaType, size, err := s.Store.Save(ctx, input.KTP)
	if err != nil {
		return Submission{}, err
	}
	removeDocument := true
	defer func() {
		if removeDocument {
			_ = s.Store.Delete(context.WithoutCancel(ctx), key)
		}
	}()

	now := s.now()
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Submission{}, fmt.Errorf("begin verification submission: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO verification_submissions (
			user_id, nik, full_name, phone_number,
			ktp_file_key, ktp_media_type, ktp_file_size, status, residence_village_code
		)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, 'pending', NULLIF($8, ''))
		RETURNING id::text`,
		input.UserID, nik, fullName, phone, key, mediaType, size, residenceVillageCode,
	).Scan(&id)
	if err != nil {
		return Submission{}, mapUniqueError(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET verification_status = 'pending', updated_at = $2 WHERE id = $1::uuid AND user_type = 'NON_ASN'`, input.UserID, now); err != nil {
		return Submission{}, fmt.Errorf("mark verification user pending: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Submission{}, fmt.Errorf("commit verification submission: %w", err)
	}
	removeDocument = false
	return Submission{
		ID:                     id,
		UserID:                 input.UserID,
		NIK:                    nik,
		FullName:               fullName,
		PhoneNumber:            phone,
		ResidenceVillageCode:   residenceVillageCode,
		Status:                 SubmissionStatusPending,
		CreatedAt:              now,
		UserVerificationStatus: SubmissionStatusPending,
		KTPAvailable:           true,
	}, nil
}

func (s *Service) LatestForUser(ctx context.Context, userID string) (Submission, error) {
	if s == nil || s.Pool == nil {
		return Submission{}, errors.New("verification service is unavailable")
	}
	row := s.Pool.QueryRow(ctx, submissionSelect+` WHERE s.user_id = $1::uuid ORDER BY s.created_at DESC LIMIT 1`, userID)
	submission, err := scanSubmission(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, ErrNotFound
	}
	return submission, err
}

func (s *Service) List(ctx context.Context, reviewerID, status string, limit int) ([]Submission, error) {
	if s == nil || s.Pool == nil {
		return nil, errors.New("verification service is unavailable")
	}
	if !isReviewer(ctx, s.Pool, reviewerID) {
		return nil, ErrForbidden
	}
	if status == "" {
		status = SubmissionStatusPending
	}
	switch status {
	case SubmissionStatusPending, SubmissionStatusApproved, SubmissionStatusRejected:
	default:
		return nil, fmt.Errorf("%w: submission status filter is invalid", ErrInvalidInput)
	}
	if limit <= 0 || limit > maxVerificationListPageSize {
		limit = defaultVerificationListPageSize
	}
	rows, err := s.Pool.Query(ctx, submissionSelect+` WHERE s.status = $1 ORDER BY s.created_at ASC LIMIT $2`, status, limit)
	if err != nil {
		return nil, fmt.Errorf("list verification submissions: %w", err)
	}
	defer rows.Close()
	submissions := make([]Submission, 0)
	for rows.Next() {
		submission, err := scanSubmission(rows)
		if err != nil {
			return nil, fmt.Errorf("scan verification submission: %w", err)
		}
		submissions = append(submissions, submission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list verification submissions: %w", err)
	}
	return submissions, nil
}

func (s *Service) Review(ctx context.Context, reviewerID, submissionID string, decision ReviewDecision) (ReviewResult, error) {
	if s == nil || s.Pool == nil {
		return ReviewResult{}, errors.New("verification service is unavailable")
	}
	if reviewerID == "" || submissionID == "" {
		return ReviewResult{}, ErrForbidden
	}
	decision.Decision = strings.TrimSpace(decision.Decision)
	note := strings.TrimSpace(decision.Note)
	if len([]rune(note)) > maxReviewNoteLength {
		return ReviewResult{}, fmt.Errorf("%w: review note is too long", ErrInvalidInput)
	}
	switch decision.Decision {
	case SubmissionStatusApproved:
	case SubmissionStatusRejected:
		if len([]rune(note)) < 3 {
			return ReviewResult{}, fmt.Errorf("%w: a review note is required when rejecting", ErrInvalidInput)
		}
	default:
		return ReviewResult{}, fmt.Errorf("%w: review decision must be approved or rejected", ErrInvalidInput)
	}

	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return ReviewResult{}, fmt.Errorf("begin verification review: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if !isReviewer(ctx, tx, reviewerID) {
		return ReviewResult{}, ErrForbidden
	}

	var (
		userID   string
		nik      string
		phone    string
		fullName string
		ktpKey   string
		status   string
	)
	err = tx.QueryRow(ctx, `
		SELECT user_id::text, nik, phone_number, full_name, ktp_file_key, status
		FROM verification_submissions
		WHERE id = $1::uuid
		FOR UPDATE`, submissionID,
	).Scan(&userID, &nik, &phone, &fullName, &ktpKey, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ReviewResult{}, ErrNotFound
	}
	if err != nil {
		return ReviewResult{}, fmt.Errorf("load verification submission: %w", err)
	}
	if status != SubmissionStatusPending {
		return ReviewResult{}, ErrNotPending
	}

	var userType, currentStatus string
	err = tx.QueryRow(ctx, `SELECT user_type, verification_status FROM users WHERE id = $1::uuid FOR UPDATE`, userID).Scan(&userType, &currentStatus)
	if err != nil {
		return ReviewResult{}, fmt.Errorf("load verification target: %w", err)
	}
	if userType != "NON_ASN" {
		return ReviewResult{}, ErrConflict
	}
	if currentStatus != SubmissionStatusPending {
		return ReviewResult{}, ErrConflict
	}

	now := s.now()
	resultStatus := ""
	if decision.Decision == SubmissionStatusApproved {
		resultStatus = DeriveStatus(decision.DTSENRegistered, decision.DIYResident)
		if _, err := tx.Exec(ctx, `
			UPDATE verification_submissions
			SET status = 'approved',
				result_verification_status = $2,
				reviewed_by = $3::uuid,
				reviewed_at = $4,
				review_note = NULLIF($5, '')
			WHERE id = $1::uuid`,
			submissionID, resultStatus, reviewerID, now, note,
		); err != nil {
			return ReviewResult{}, mapUniqueError(err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE users
			SET nik = $2,
				phone_number = $3,
				verification_status = $4,
				verified_by = $5::uuid,
				verified_at = $6,
				dtsen_found = $7,
				ktp_file_key = $8,
				updated_at = $6
			WHERE id = $1::uuid`,
			userID, nik, phone, resultStatus, reviewerID, now, decision.DTSENRegistered, ktpKey,
		); err != nil {
			return ReviewResult{}, mapUniqueError(err)
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE verification_submissions
			SET status = 'rejected',
				result_verification_status = NULL,
				reviewed_by = $2::uuid,
				reviewed_at = $3,
				review_note = $4
			WHERE id = $1::uuid`,
			submissionID, reviewerID, now, note,
		); err != nil {
			return ReviewResult{}, fmt.Errorf("reject verification submission: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE users
			SET verification_status = 'rejected',
				verified_by = NULL,
				verified_at = NULL,
				dtsen_found = NULL,
				updated_at = $2
			WHERE id = $1::uuid`,
			userID, now,
		); err != nil {
			return ReviewResult{}, fmt.Errorf("reject verification user: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return ReviewResult{}, fmt.Errorf("commit verification review: %w", err)
	}
	return ReviewResult{
		SubmissionID:       submissionID,
		Status:             decision.Decision,
		VerificationStatus: resultStatus,
	}, nil
}

func (s *Service) OpenDocument(ctx context.Context, actorID, submissionID string) (io.ReadCloser, string, error) {
	if s == nil || s.Pool == nil || s.Store == nil {
		return nil, "", errors.New("verification service is unavailable")
	}
	if actorID == "" || submissionID == "" {
		return nil, "", ErrForbidden
	}
	var ownerID, key string
	err := s.Pool.QueryRow(ctx, `SELECT user_id::text, ktp_file_key FROM verification_submissions WHERE id = $1::uuid`, submissionID).Scan(&ownerID, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("load verification document: %w", err)
	}
	if actorID != ownerID && !isReviewer(ctx, s.Pool, actorID) {
		return nil, "", ErrForbidden
	}
	reader, mediaType, err := s.Store.Open(ctx, key)
	if err != nil {
		if errors.Is(err, ErrInvalidDocumentKey) {
			return nil, "", ErrNotFound
		}
		return nil, "", err
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO verification_document_access (submission_id, user_id) VALUES ($1::uuid, $2::uuid)`, submissionID, actorID); err != nil {
		_ = reader.Close()
		return nil, "", fmt.Errorf("record verification document access: %w", err)
	}
	return reader, mediaType, nil
}

const submissionSelect = `
	SELECT s.id::text, s.user_id::text, s.nik, s.full_name, s.phone_number,
		s.status, COALESCE(s.result_verification_status, ''), COALESCE(s.review_note, ''),
		s.created_at, s.reviewed_at, COALESCE(u.email, ''), u.verification_status,
		s.ktp_file_key IS NOT NULL, COALESCE(s.residence_village_code, ''), COALESCE(v.nama, '')
	FROM verification_submissions s
	JOIN users u ON u.id = s.user_id
	LEFT JOIN wilayah v ON v.kode = s.residence_village_code`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSubmission(row rowScanner) (Submission, error) {
	var submission Submission
	err := row.Scan(
		&submission.ID, &submission.UserID, &submission.NIK, &submission.FullName, &submission.PhoneNumber,
		&submission.Status, &submission.ResultStatus, &submission.ReviewNote,
		&submission.CreatedAt, &submission.ReviewedAt, &submission.UserEmail, &submission.UserVerificationStatus,
		&submission.KTPAvailable, &submission.ResidenceVillageCode, &submission.ResidenceVillageName,
	)
	if err != nil {
		return submission, err
	}
	submission.CreatedAt = submission.CreatedAt.UTC()
	if submission.ReviewedAt != nil {
		reviewedAt := submission.ReviewedAt.UTC()
		submission.ReviewedAt = &reviewedAt
	}
	return submission, nil
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func isReviewer(ctx context.Context, query rowQuerier, userID string) bool {
	if userID == "" {
		return false
	}
	var found bool
	err := query.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_role_assignments
			WHERE user_id = $1::uuid
				AND role_code = 'kia.diy'
				AND is_active
				AND scope_region_id IS NULL
				AND scope_facility_id IS NULL
		)`, userID,
	).Scan(&found)
	return err == nil && found
}

func mapUniqueError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "verification_submissions_one_pending_idx":
			return ErrAlreadyPending
		case "verification_submissions_pending_nik_idx":
			return fmt.Errorf("%w: NIK is already awaiting review", ErrConflict)
		case "users_nik_key":
			return fmt.Errorf("%w: NIK is already linked to another account", ErrConflict)
		default:
			return fmt.Errorf("%w: duplicate verification data", ErrConflict)
		}
	}
	return err
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
