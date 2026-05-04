func nextPermutation(nums []int) {
	n := len(nums)

	// 1. Find first decreasing element from right
	i := n - 2
	for i >= 0 && nums[i] >= nums[i+1] {
		i--
	}

	// 2. If found, swap with next greater element on right
	if i >= 0 {
		j := n - 1
		for nums[j] <= nums[i] {
			j--
		}
		nums[i], nums[j] = nums[j], nums[i]
	}

	// 3. Reverse the suffix
	left, right := i+1, n-1
	for left < right {
		nums[left], nums[right] = nums[right], nums[left]
		left++
		right--
	}
}