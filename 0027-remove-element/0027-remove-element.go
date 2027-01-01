func removeElement(nums []int, val int) int {
    count := 0
    cursor := 0
    for i := 0; i < len(nums); i++ {
        if nums[i] == val {
            // skip && increment count
            count += 1
        } else {
            // copy element to cursor
            nums[cursor] = nums[i]
            cursor += 1
        }
    }
    return len(nums) - count
}