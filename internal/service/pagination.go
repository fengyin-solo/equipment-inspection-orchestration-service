package service

// paginate 对已排序的切片进行分页截取，返回当前页元素与总数。
func paginate[T any](items []T, page, size int) ([]T, int, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	total := len(items)
	start := (page - 1) * size
	if start >= total {
		return []T{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}
