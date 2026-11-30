func maxSlidingWindow(nums []int, k int) []int {
    n := len(nums)
	result := make([]int, 0, n-k+1)
	deque := make([]int, 0, n) 
	head := 0 
	                 
	for i := 0; i < n; i++ {
		if head < len(deque) && deque[head] <= i-k {
			head++
		}

		for len(deque) > head && nums[deque[len(deque)-1]] < nums[i] {
			deque = deque[:len(deque)-1]
		}

		deque = append(deque, i)

		if i >= k-1 {
			result = append(result, nums[deque[head]])
		}
	}

	return result
}