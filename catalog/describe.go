package catalog

// Describe returns a short human label for a status, used by the ops page.
func Describe(status string) string {
	switch status {
	case StatusIngested:
		return "已入库"
	case StatusApplied:
		return "已应用差量"
	case StatusVerified:
		return "已校验"
	case StatusStale:
		return "陈旧"
	default:
		return status
	}
}

// DescribeOp returns a short human label for an operation.
func DescribeOp(op string) string {
	switch op {
	case OpIngest:
		return "入库"
	case OpApply:
		return "应用差量"
	case OpDelta:
		return "计算差量"
	case OpVerify:
		return "校验"
	case OpDelete:
		return "删除"
	default:
		return op
	}
}

// Color returns a tailwind-ish hex color for a status badge.
func Color(status string) string {
	switch status {
	case StatusIngested:
		return "#3b82f6"
	case StatusApplied:
		return "#a855f7"
	case StatusVerified:
		return "#22c55e"
	case StatusStale:
		return "#ef4444"
	default:
		return "#64748b"
	}
}

// Icon returns an emoji for a status, used in the ops page badges.
func Icon(status string) string {
	switch status {
	case StatusIngested:
		return "📥"
	case StatusApplied:
		return "🧩"
	case StatusVerified:
		return "✅"
	case StatusStale:
		return "⚠️"
	default:
		return "•"
	}
}
