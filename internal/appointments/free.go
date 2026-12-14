package appointments

import (
    "context"
    "time"
)

func (r *Repository) freeSlots(
    ctx context.Context,
    doctorID string,
    day time.Time,
    length time.Duration,
) ([]Slot, error) {
    y, m, d := day.Date()
    midnight := time.Date(y, m, d, 0, 0, 0, 0, wat)

    off, err := r.onLeave(ctx, doctorID, midnight)
    if err != nil || off {
        return []Slot{}, err
    }

    blocks, err := r.hours(ctx, doctorID, int(midnight.Weekday()))
    if err != nil {
        return nil, err
    }

    taken, err := r.busy(ctx, doctorID, midnight, midnight.AddDate(0, 0, 1))
    if err != nil {
        return nil, err
    }

    free := []Slot{}

    for _, b := range blocks {
        start := midnight.Add(time.Duration(b.Starts) * time.Second)
        end := midnight.Add(time.Duration(b.Ends) * time.Second)

        for t := start; !t.Add(length).After(end); t = t.Add(length) {
            s := Slot{t, t.Add(length)}

            if t.After(time.Now()) && !clashes(s, taken) {
                free = append(free, s)
            }
        }
    }

    return free, nil
}

func (r *Repository) onLeave(
    ctx context.Context,
    doctorID string,
    day time.Time,
) (bool, error) {
    var off bool

    err := r.db.QueryRow(ctx, `
        SELECT EXISTS (
          SELECT 1 FROM doctor_time_off
          WHERE doctor_id = $1
          AND $2::date BETWEEN starts_on AND ends_on
        )`, doctorID, day.Format(time.DateOnly),
    ).Scan(&off)

    return off, err
}

func clashes(s Slot, taken []Slot) bool {
    for _, b := range taken {
        if s.StartsAt.Before(b.EndsAt) && b.StartsAt.Before(s.EndsAt) {
            return true
        }
    }

    return false
}