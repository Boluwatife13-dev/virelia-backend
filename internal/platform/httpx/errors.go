package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgconn"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

func newError(status int, message string) *Error {
	return &Error{status, message}
}

type AllergyError struct {
	Matches []string
}

func (e *AllergyError) Error() string {
	return "patient is allergic to " +
		strings.Join(e.Matches, ", ") +
		". Add allergy_override with a reason to continue"
}

var (
	ErrLoginRequired   = newError(401, "please log in")
	ErrInvalidToken    = newError(401, "invalid or expired token")
	ErrWrongLogin      = newError(401, "invalid email or password")
	ErrWrongPassword   = newError(400, "current password is incorrect")
	ErrBadPassword     = newError(403, "wrong password")
	ErrInvalidCode     = newError(400, "invalid or expired code")
	ErrNotVerified     = newError(403, "please verify your email first")
	ErrInactive        = newError(403, "this account is not active")
	ErrAccountExists   = newError(409, "email, phone or NIN already registered")
	ErrAccountNotFound = newError(404, "account not found")
	ErrBadDOB          = newError(400, "enter a valid date of birth")
	ErrBadClaim        = newError(400, "invalid or expired claim code")
	ErrTooYoung        = newError(403, "patients under 18 can't claim an account yet")
)

var (
	ErrUseKey           = newError(403, "platform admins must log in with their security key")
	ErrNotPlatformAdmin = newError(403, "only platform admins use security keys")
	ErrNoKey            = newError(400, "no security key registered")
	ErrHasKey           = newError(400, "you already have a key, log in with it")
	ErrKeyCheckFailed   = newError(401, "security key check failed")
	ErrKeyExpired       = newError(400, "this request expired, please start again")
)

var (
	ErrForbidden    = newError(403, "you do not have access to this")
	ErrNotPatient   = newError(403, "only patients can edit this profile")
	ErrNotTreating  = newError(403, "you are not treating this patient")
	ErrTooManyTries = newError(429, "too many attempts, try again later")
)

var (
	ErrNotPending        = newError(404, "hospital not found or already reviewed")
	ErrNeedsSecond       = newError(409, "a different admin must check this hospital first")
	ErrBadExpiry         = newError(400, "licence expiry must be a future date")
	ErrNoApplication     = newError(404, "application not found")
	ErrApplicationClosed = newError(409, "this application is no longer open")
	ErrBadDocument       = newError(400, "upload a PDF, JPG or PNG under 5 MB")
	ErrDocumentNotFound  = newError(404, "document not found")
	ErrHospitalNotFound  = newError(404, "hospital not found")
	ErrFacilityState     = newError(404, "hospital not found or not in that state")
)

var (
	ErrStaffExists   = newError(409, "this email or phone is already registered")
	ErrStaffNotFound = newError(404, "staff member not found")
	ErrBadInvite     = newError(400, "this invite is invalid or has expired")
	ErrSelf          = newError(400, "you cannot do this to your own account")
)

var (
	ErrPatientNotFound      = newError(404, "patient not found")
	ErrPatientExists        = newError(409, "a patient with this NIN already exists")
	ErrFutureBirthDate      = newError(400, "date of birth can't be in the future")
	ErrNoSearchTerm         = newError(400, "give a phone, NIN or network ID")
	ErrNoClaimablePatient   = newError(404, "patient not found or already has an online account")
	ErrNoWalkIn             = newError(404, "walk-in patient not found at your hospital or already has an online account")
	ErrGuardianNotFound     = newError(404, "guardian not found")
	ErrGuardianLinkNotFound = newError(404, "link not found")
	ErrNotChild             = newError(400, "the child must be under 18")
)

var (
	ErrDoctorNotFound      = newError(404, "doctor not found or not taking bookings")
	ErrAppointmentNotFound = newError(404, "appointment not found or cannot be changed")
	ErrOtherHospital       = newError(403, "this doctor works at another hospital")
	ErrBadDay              = newError(400, "date must look like 2026-12-01")
	ErrBadSlot             = newError(400, "pick one of the doctor's free times")
	ErrSlotTaken           = newError(409, "that time is no longer free")
	ErrBadHours            = newError(400, "each block must end after it starts")
	ErrBadTimeOffDates     = newError(400, "end date must be on or after start, and not in the past")
	ErrTimeOffNotFound     = newError(404, "time off not found")
)

var (
	ErrRecordNotFound   = newError(404, "record not found")
	ErrRecordNotAllowed = newError(403, "you cannot see or change this record")
	ErrOldVersion       = newError(409, "only the latest version can be corrected")
	ErrRecordTooBig     = newError(400, "record details are too long")
	ErrEntryNotFound    = newError(404, "record entry not found")
	ErrOpenDispute      = newError(409, "this entry already has an open dispute")
	ErrDisputeNotFound  = newError(404, "dispute not found or already handled")
)

var (
	ErrFileNotFound   = newError(404, "file not found")
	ErrFileNotAllowed = newError(403, "you cannot see this patient's files")
	ErrFileType       = newError(415, "only PDF, JPG and PNG files are allowed")
	ErrFileTooBig     = newError(413, "file is larger than 5 MB")
	ErrFileEmpty      = newError(400, "file is empty")
	ErrFileForm       = newError(400, "send a file, a title and a doc_type")
)

var (
	ErrTransferNotFound     = newError(404, "transfer not found or already handled")
	ErrTransferSameHospital = newError(400, "you cannot request records from your own hospital")
	ErrNoRecordsToTransfer  = newError(404, "no records for this patient at that hospital, or the appointment is not at your hospital")
	ErrReferralPatient      = newError(404, "patient or hospital not found, or not your patient")
	ErrReferralNotFound     = newError(404, "referral not found or already handled")
	ErrReferSameHospital    = newError(400, "you cannot refer to your own hospital")
	ErrReferralWrongPatient = newError(400, "network ID does not match this referral")
)

var (
	ErrPrescriptionNotFound = newError(404, "prescription not found or not active")
	ErrAllergyExists        = newError(409, "this allergy is already recorded")
	ErrLabNotFound          = newError(404, "lab order not found or already done")
	ErrNotRatable           = newError(404, "appointment not found or not completed")
	ErrRated                = newError(409, "you already rated this visit")
	ErrConsultNotFound      = newError(404, "appointment not found")
	ErrConsultClosed        = newError(409, "this appointment is closed for messages")
	ErrNotConsultDoctor     = newError(403, "only the doctor can start a video call")
	ErrNoVideo              = newError(404, "no video call has been started yet")
	ErrNoticeNotFound       = newError(404, "notification not found")
)

var (
	ErrNotFound         = newError(404, "not found")
	ErrBadDate          = newError(400, "invalid date or time")
	ErrDateRange        = newError(400, "date or time is out of range")
	ErrMissingValue     = newError(400, "a required value is missing")
	ErrBadLink          = newError(400, "a linked record does not exist")
	ErrDuplicate        = newError(409, "this already exists")
	ErrNotAllowed       = newError(400, "a value is not allowed")
	ErrTimeout          = newError(504, "the request took too long, please try again")
	ErrServer           = newError(500, "something went wrong")
	ErrEmailFailed      = newError(502, "the email could not be sent")
	ErrSMSFailed        = newError(502, "the text message could not be sent")
	ErrBadEncryptionKey = newError(500, "ENCRYPTION_KEY must be 64 hex characters")
	ErrDecryptFailed    = newError(500, "could not decrypt")
)

var dbErrors = map[string]*Error{
	"22P02": ErrNotFound,
	"22007": ErrBadDate,
	"22008": ErrDateRange,
	"23502": ErrMissingValue,
	"23503": ErrBadLink,
	"23505": ErrDuplicate,
	"23514": ErrNotAllowed,
}

func init() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}

	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.Split(f.Tag.Get("json"), ",")[0]

		if name == "" || name == "-" {
			return f.Name
		}

		return name
	})
}

func Fail(c *gin.Context, err error, known map[error]int) {
	if errors.Is(err, context.Canceled) {
		c.Abort()
		return
	}

	var allergy *AllergyError

	if errors.As(err, &allergy) {
		c.AbortWithStatusJSON(409, gin.H{
			"error":     allergy.Error(),
			"allergies": allergy.Matches,
		})
		return
	}

	e := match(err, known)

	if e.Status >= 500 {
		log.Printf("%s %s failed: %v",
			c.Request.Method, c.Request.URL.Path, err)
	}

	c.AbortWithStatusJSON(e.Status, gin.H{"error": e.Message})
}

func FailOr(c *gin.Context, err error, fallback *Error) {
	var own *Error

	if !errors.As(err, &own) {
		err = fallback
	}

	Fail(c, err, nil)
}

func match(err error, known map[error]int) *Error {
	var own *Error

	if errors.As(err, &own) {
		return own
	}

	for e, code := range known {
		if errors.Is(err, e) {
			return newError(code, e.Error())
		}
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		if e, ok := dbErrors[pgErr.Code]; ok {
			return e
		}
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return ErrTimeout
	}

	return ErrServer
}

func BindMessage(err error) string {
	var fields validator.ValidationErrors
	var syntax *json.SyntaxError
	var wrongType *json.UnmarshalTypeError

	switch {
	case errors.As(err, &fields):
		return fieldMessage(fields[0])
	case errors.As(err, &wrongType):
		return wrongType.Field + " has the wrong type"
	case errors.As(err, &syntax):
		return "the request body is not valid JSON"
	case errors.Is(err, io.EOF):
		return "the request body is empty"
	}

	return "invalid request"
}

func fieldMessage(f validator.FieldError) string {
	name := f.Field()

	switch f.Tag() {
	case "required":
		return name + " is required"
	case "email":
		return name + " must be a valid email address"
	case "e164":
		return name + " must be in international format, like +2348012345678"
	case "datetime":
		return name + " must be a date like 2026-12-31"
	case "uuid":
		return name + " must be a valid ID"
	case "numeric":
		return name + " must contain only digits"
	case "oneof":
		return name + " must be one of: " + f.Param()
	case "len":
		return name + " must be exactly " + f.Param() + " characters"
	case "max":
		return name + " is too long (max " + f.Param() + ")"
	case "min":
		return name + " is too short (min " + f.Param() + ")"
	}

	return name + " is not valid"
}

var ErrSearchTooShort = newError(400, "type at least 3 characters to search")

var ErrChooseHospital = newError(400, "choose a hospital first")
var ErrNotYourHospital = newError(403, "you can only see doctors at your own hospitals")
