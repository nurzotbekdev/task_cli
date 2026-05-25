package helper

func FormatPriority(p string) string {
	switch p {
	case "high":
		return "🔴 high"
	case "medium":
		return "🟡 medium"
	case "low":
		return "🟢 low"
	default:
		return p
	}
}
