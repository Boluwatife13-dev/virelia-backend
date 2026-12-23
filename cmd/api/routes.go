package main

import (
    "time"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"

    "virelia/internal/appointments"
    "virelia/internal/audit"
    "virelia/internal/auth"
	"virelia/internal/avatar"
    "virelia/internal/care"
    "virelia/internal/consult"
	"virelia/internal/contact"
	"virelia/internal/notify"
    "virelia/internal/directory"
    "virelia/internal/facilities"
    "virelia/internal/files"
    "virelia/internal/guardians"
    "virelia/internal/keys"
    "virelia/internal/labs"
    "virelia/internal/manage"
    "virelia/internal/patients"
    "virelia/internal/platform/config"
    mw "virelia/internal/platform/middleware"
    "virelia/internal/prescriptions"
    "virelia/internal/records"
    "virelia/internal/referrals"
    "virelia/internal/staff"
    "virelia/internal/transfers"
    "virelia/web"
)

func setupRoutes(
    router *gin.Engine,
    db *pgxpool.Pool,
    cfg config.Config,
) {
    s := buildServices(db, cfg)

    router.GET("/health", health(db))

    router.NoRoute(func(c *gin.Context) {
        c.JSON(404, gin.H{"error": "not found"})
    })

    api := router.Group("/api/v1")

    api.Use(mw.RateLimit(60, time.Minute))

    api.Use(audit.Middleware(s.audit))

    login := mw.RequireLogin(cfg.JWTSecret, cfg.FrontendURLs)

	avatar.Routes(api, db, login)

	contact.Routes(api, notify.Brevo{APIKey: cfg.BrevoAPIKey, From: cfg.EmailFrom}, cfg.EmailFrom)

    hospitalAdmin := mw.RequireRole(auth.RoleHospitalAdmin)
    platformAdmin := mw.RequireRole(auth.RolePlatformAdmin)
    frontDesk := mw.RequireRole(auth.RoleFrontDesk)
    patient := mw.RequireRole(auth.RolePatient)
    doctor := mw.RequireRole(auth.RoleDoctor)
    clinical := mw.RequireRole(auth.RolePatient, auth.RoleDoctor)

    auth.Routes(api, s.auth, login)

    guardians.PatientRoutes(api, s.guardians, login, patient)

    staff.Routes(api, s.staff, login, hospitalAdmin)

    patients.Routes(api, s.patients, login, frontDesk)
    guardians.Routes(api, s.guardians, login, frontDesk)

    facilities.Routes(api, s.facilities, login, platformAdmin)
    facilities.PublicRoutes(api, s.facilities)
    staff.PlatformRoutes(api, s.staff, login, platformAdmin)

    keys.Routes(api, s.keys, login, platformAdmin)

    directory.Routes(api, s.directory, login, doctor)

    appointments.PublicRoutes(api, s.appointments)
    appointments.PatientRoutes(api, s.appointments, s.transfers, login, patient)
    appointments.DeskRoutes(api, s.appointments, login, frontDesk)
    appointments.DoctorRoutes(api, s.appointments, login, doctor)
    records.PatientRoutes(api, s.records, login, patient)
    records.DoctorRoutes(api, s.records, s.audit, login, doctor)
    records.AdminRoutes(api, s.records, login, hospitalAdmin)
    transfers.PatientRoutes(api, s.transfers, login, patient)
    transfers.AdminRoutes(api, s.transfers, login, hospitalAdmin)
    transfers.ConsentRoutes(api, s.transfers, login, patient, frontDesk, hospitalAdmin)
    referrals.Routes(api, s.referrals, login, patient, doctor, frontDesk, hospitalAdmin)
    files.PatientRoutes(api, s.files, login, patient)
    files.DoctorRoutes(api, s.files, s.audit, login, doctor)
    files.HospitalRoutes(api, s.files, login, hospitalAdmin)
    audit.PatientRoutes(api, s.audit, login, patient)
    audit.HospitalRoutes(api, s.audit, login, hospitalAdmin)
    audit.PlatformRoutes(api, s.audit, login, platformAdmin)

    prescriptions.DoctorRoutes(api, s.prescriptions, s.audit, login, doctor)
    prescriptions.DeskRoutes(api, s.prescriptions, login, frontDesk)
	prescriptions.DeskList(api, s.prescriptions, login, frontDesk)
    prescriptions.PatientRoutes(api, s.prescriptions, login, patient)

    labs.DoctorRoutes(api, s.labs, s.audit, login, doctor)
    labs.DeskRoutes(api, s.labs, login, frontDesk)
    labs.PatientRoutes(api, s.labs, login, patient)

    care.DoctorRoutes(api, s.care, s.audit, login, doctor)
    care.PatientRoutes(api, s.care, login, patient)
    care.HospitalRoutes(api, s.care, login, hospitalAdmin)

    consult.Routes(api, s.consult, login, clinical)

    manage.Routes(api, s.manage, manage.Guards{
        Login:    login,
        Platform: platformAdmin,
        Hospital: hospitalAdmin,
        Doctor:   doctor,
        Desk:     frontDesk,
        Patient:  patient,
    })

    router.GET("/key-test", func(c *gin.Context) {
        c.Data(200, "text/html; charset=utf-8", web.KeyTest)
    })
}

func health(db *pgxpool.Pool) gin.HandlerFunc {
    return func(c *gin.Context) {
        status := "ok"

        if db.Ping(c) != nil {
            status = "down"
        }

        c.JSON(200, gin.H{"app": "Virelia", "database": status})
    }
}