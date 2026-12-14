package consult

import (
    "context"
    "crypto/rand"
    "encoding/hex"
    "log"
)

const meetBase = "https://meet.jit.si/virelia-"

func room() string {
    b := make([]byte, 10)
    rand.Read(b)

    return meetBase + hex.EncodeToString(b)
}

func (s *Service) StartVideo(
    ctx context.Context,
    appointmentID, userID string,
) (string, error) {
    v, err := s.visit(ctx, appointmentID, userID)
    if err != nil {
        return "", err
    }

    if !v.IsDoctor {
        return "", ErrNotDoctor
    }

    if v.Status != "booked" && v.Status != "checked_in" {
        return "", ErrClosed
    }

    if v.MeetingURL != nil {
        return *v.MeetingURL, nil
    }

    url := room()

    _, err = s.db.Exec(ctx, `
        UPDATE appointments
        SET meeting_url = $2, updated_at = now()
        WHERE id::text = $1`,
        appointmentID, url)
    if err != nil {
        return "", err
    }

    if v.Phone != nil {
        go s.textLink(*v.Phone, url)
    }

    return url, nil
}

func (s *Service) Video(
    ctx context.Context,
    appointmentID, userID string,
) (string, error) {
    v, err := s.visit(ctx, appointmentID, userID)
    if err != nil {
        return "", err
    }

    if v.MeetingURL == nil {
        return "", ErrNoVideo
    }

    return *v.MeetingURL, nil
}

func (s *Service) textLink(phone, url string) {
    text := "Virelia: your doctor has started your " +
        "video consultation. Join here: " + url

    err := s.sms.SendSMS(context.Background(), phone, text)
    if err != nil {
        log.Printf("video link sms failed: %v", err)
    }
}