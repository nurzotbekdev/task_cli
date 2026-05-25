package validators

import (
	"errors"
	"strings"
)

func TaskValidator(title, priority string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("Title is required")
	}
	if len(title) < 3 {
		return errors.New("Title is too short")
	}

	priority = strings.TrimSpace(strings.ToLower(priority))
	switch priority {
	case "high", "medium", "low":
		return nil
	default:
		return errors.New("Priority must be: high, medium or low")
	}
}

func TaskUpdateValidator(title, status, priority *string) error {
	if title != nil {
		*title = strings.TrimSpace(*title)
		if len(*title) < 3 {
			return errors.New("Title must be at least 3 characters long")
		}
	}

	if status != nil {
		*status = strings.TrimSpace(strings.ToLower(*status))
		switch *status {
		case "pending", "done":

		default:
			return errors.New("status must be one of: pending, done")
		}
	}

	if priority != nil {
		*priority = strings.TrimSpace(strings.ToLower(*priority))
		switch *priority {
		case "high", "medium", "low":

		default:
			return errors.New("priority must be one of: high, medium, low")
		}
	}

	return nil
}
