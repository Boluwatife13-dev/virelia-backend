package support

import "time"

type Account struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	Role          string    `json:"role"`
	Hospital      *string   `json:"hospital"`
	Status        string    `json:"status"`
	EmailVerified bool      `json:"email_verified"`
	TwoFactor     bool      `json:"two_factor"`
	CreatedAt     time.Time `json:"created_at"`
}

type Network struct {
	Hospitals      int64 `json:"hospitals"`
	Pending        int64 `json:"pending"`
	Suspended      int64 `json:"suspended"`
	Patients       int64 `json:"patients"`
	OnlinePatients int64 `json:"online_patients"`
	Doctors        int64 `json:"doctors"`
	Appointments   int64 `json:"appointments_30d"`
	OpenReferrals  int64 `json:"open_referrals"`
	OpenTransfers  int64 `json:"open_transfers"`
}

type Hospital struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	State             string   `json:"state"`
	Status            string   `json:"status"`
	Staff             int64    `json:"staff"`
	Doctors           int64    `json:"doctors"`
	Patients          int64    `json:"patients"`
	Appointments      int64    `json:"appointments_30d"`
	ReferralsSent     int64    `json:"referrals_sent"`
	ReferralsReceived int64    `json:"referrals_received"`
	TransfersAsked    int64    `json:"transfers_requested"`
	TransfersHeld     int64    `json:"transfers_received"`
	ReferralHours     *float64 `json:"avg_referral_reply_hours"`
	TransferHours     *float64 `json:"avg_transfer_reply_hours"`
}
