func removeDuplicates(nums []int) int {
    mem := make(map[int]int)
    cursor := 0
    for i := 0; i < len(nums); i++ {
        if mem[nums[i]] == 0 {
            nums[cursor] = nums[i]
            cursor += 1
        }
        mem[nums[i]]++
    }
    return cursor
}