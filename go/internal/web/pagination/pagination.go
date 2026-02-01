package pagination

type PageItem struct {
	Number     int
	IsEllipsis bool
	IsActive   bool
}

// CalculateTotalPages calculates total pages based on total items and limit
func CalculateTotalPages(total int64, limit int) int {
	if limit <= 0 {
		return 1
	}
	return int((total + int64(limit) - 1) / int64(limit))
}

// Make creates a list of pages
func Make(current, total int) []PageItem {
	if total <= 1 {
		return nil
	}
	var res []PageItem

	add := func(num int) {
		res = append(res, PageItem{
			Number:   num,
			IsActive: num == current,
		})
	}

	addEllipsis := func() {
		res = append(res, PageItem{IsEllipsis: true})
	}

	if total <= 7 {
		for i := 1; i <= total; i++ {
			add(i)
		}
		return res
	}

	add(1)

	start := current - 2
	end := current + 2

	if start <= 2 {
		start = 2
		end = 5
	}

	if end >= total-1 {
		end = total - 1
		start = total - 4
	}

	if start > 2 {
		addEllipsis()
	}

	for i := start; i <= end; i++ {
		add(i)
	}

	if end < total-1 {
		addEllipsis()
	}

	add(total)

	return res
}
