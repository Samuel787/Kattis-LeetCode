func removeElement(nums []int, val int) int {
    count := 0
    cursor := 0
    for i := 0; i < len(nums); i++ {
        if nums[i] != val {
            // copy element to cursor
            nums[cursor] = nums[i]
            count += 1
            cursor += 1 
        }
    }
    return count
}