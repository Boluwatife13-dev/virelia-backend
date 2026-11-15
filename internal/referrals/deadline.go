package referrals

import "time"

var wat = time.FixedZone("WAT", 60*60)

func respondBy(urgency string, from time.Time) time.Time {
	if urgency == "urgent" {
		return from.Add(4 * time.Hour)
	}

	day := from.In(wat)
	added := 0

	for added < 2 {
		day = day.AddDate(0, 0, 1)

		weekend := day.Weekday() == time.Saturday ||
			day.Weekday() == time.Sunday

		if !weekend {
			added++
		}
	}

	return day
}
