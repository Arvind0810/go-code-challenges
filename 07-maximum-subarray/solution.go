package maxsubarray

// MaxSubArray returns the largest sum of any non-empty contiguous subarray of
// nums. nums is guaranteed to contain at least one element.
func MaxSubArray(nums []int) int {
	// TODO: implement
	cur := nums[0]
	best := nums[0]

	for _, x := range nums[1:] {
		cur = max(x, cur+x)
		best = max(best, cur)
	}
	return best
}
