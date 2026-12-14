package main

import (
    "log"

    "github.com/jackc/pgx/v5/pgxpool"

    "virelia/internal/appointments"
    "virelia/internal/audit"
    "virelia/internal/auth"
    "virelia/internal/care"
    "virelia/internal/consult"
    "virelia/internal/directory"
    "virelia/internal/facilities"
    "virelia/internal/files"
    "virelia/internal/guardians"
    "virelia/internal/keys"
    "virelia/internal/labs"
    "virelia/internal/manage"
    "virelia/internal/notify"
    "virelia/internal/patients"
    "virelia/internal/platform/config"
    "virelia/internal/platform/crypt"
    "virelia/internal/prescriptions"
    "virelia/internal/records"
    "virelia/internal/referrals"
    "virelia/internal/staff"
    "virelia/internal/transfers"
)

type services struct {
    auth       *auth.Service
    staff      *staff.Service
    facilities *facilities.Service
    patients   *patients.Service
    guardians  *guardians.Service
    keys       *keys.Service
    audit      *audit.Service

    directory    *directory.Service
    appointments *appointments.Service
    records      *records.Service
    transfers    *transfers.Service
    referrals    *referrals.Service
    files        *files.Service

    prescriptions *prescriptions.Service
    labs          *labs.Service
    care          *care.Service
    consult       *consult.Service
    manage        *manage.Service
}

func buildServices(
    db *pgxpool.Pool,
    cfg config.Config,
) services {
    mailer := notify.Brevo{
        APIKey: cfg.BrevoAPIKey,
        From:   cfg.EmailFrom,
    }

    box, err := crypt.New(cfg.EncryptionKey)
    if err != nil {
        log.Fatal(err)
    }

    authService := auth.NewService(
        auth.NewRepository(db),
        mailer,
        cfg.JWTSecret,
        box,
    )

    staffService := staff.NewService(
        staff.NewRepository(db),
        mailer,
        authService,
        cfg.FrontendURLs[0],
    )

    facilityService := facilities.NewService(
        facilities.NewRepository(db),
        mailer,
        staffService,
    )

    patientService := patients.NewService(
        patients.NewRepository(db),
        authService,
    )

    guardianService := guardians.NewService(
        guardians.NewRepository(db),
        authService,
    )

    origins := append(
        cfg.FrontendURLs,
        "http://localhost:"+cfg.Port,
    )

    keyService, err := keys.NewService(
        keys.NewRepository(db),
        authService,
        cfg.WebAuthnRPID,
        origins,
    )
    if err != nil {
        log.Fatal(err)
    }

    sms := notify.Termii{
        APIKey:   cfg.TermiiAPIKey,
        SenderID: cfg.SMSSenderID,
        BaseURL:  cfg.TermiiURL,
    }

    appointmentService := appointments.NewService(
        appointments.NewRepository(db),
        sms,
    )

    return services{
        auth:       authService,
        staff:      staffService,
        facilities: facilityService,
        patients:   patientService,
        guardians:  guardianService,
        keys:       keyService,
        audit:      audit.NewService(audit.NewRepository(db)),

        directory: directory.NewService(
            directory.NewRepository(db),
        ),

        appointments: appointmentService,

        records: records.NewService(
            records.NewRepository(db),
        ),

        transfers: transfers.NewService(
            transfers.NewRepository(db),
        ),

        referrals: referrals.NewService(
            referrals.NewRepository(db),
            appointmentService,
        ),

        files: files.NewService(
            files.NewRepository(db),
        ),

        prescriptions: prescriptions.NewService(db),
        labs:          labs.NewService(db, sms),
        care:          care.NewService(db),
        consult:       consult.NewService(db, sms),
        manage:        manage.NewService(db),
    }
}