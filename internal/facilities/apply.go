package facilities

import (
	"context"
	"crypto/rand"
	"errors"
	"html"
	"strings"
	"time"
)

var ErrBadExpiry = errors.New(
	"licence expiry must be a future date",
)

func trackingCode() string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

	b := make([]byte, 12)
	rand.Read(b)

	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}

	return "VF-" + string(b)
}

func text(s string) *string {
	s = strings.TrimSpace(s)
	return &s
}

func (s *Service) Apply(
	ctx context.Context,
	req ApplyRequest,
) (*Facility, error) {
	expiry, err := time.Parse("2006-01-02", req.LicenceExpiresAt)

	if err != nil || expiry.Before(time.Now()) {
		return nil, ErrBadExpiry
	}

	f := &Facility{
		Name:             strings.TrimSpace(req.Name),
		Type:             req.Type,
		LicenceNumber:    strings.TrimSpace(req.LicenceNumber),
		LicenceExpiresAt: expiry,
		State:            req.State,
		Address:          req.Address,
		Email:            strings.ToLower(req.Email),
		Phone:            req.Phone,
		AdminFirstName:   req.AdminFirstName,
		AdminLastName:    req.AdminLastName,
		AdminEmail:       strings.ToLower(req.AdminEmail),
		FacilityCode:     text(req.FacilityCode),
		DirectorName:     text(req.DirectorName),
		DirectorPhone:    text(req.DirectorPhone),
		TrackingCode:     trackingCode(),
	}

	err = s.repo.Create(ctx, f)
	if err != nil {
		return nil, err
	}

	name := html.EscapeString(f.Name)

	s.mailer.SendAll(ctx, []string{f.Email},
		"Your Virelia application",
		"<p>We received the application for "+name+".</p>"+
			"<p>Your tracking code is <b>"+f.TrackingCode+
			"</b>. Use it to upload documents and check "+
			"your status.</p>",
	)

	admins, _ := s.repo.PlatformAdminEmails(ctx)
	state := html.EscapeString(f.State)

	s.mailer.SendAll(ctx, admins, "New hospital application",
		"<p>"+name+" in "+state+" has applied to join Virelia.</p>",
	)

	return f, nil
}