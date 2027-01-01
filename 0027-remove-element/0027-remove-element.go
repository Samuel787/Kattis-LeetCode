func removeElement(nums []int, val int) int {
    count := 0
    for i := 0; i < len(nums); i++ {
        if nums[i] != val {
            // copy element to cursor
            nums[count] = nums[i]
            count += 1
        }
    }
    return count
}