func climbStairs(n int) int {
    mem := []int{1, 1}
    curr := 2
    for curr <= n {
        ways := mem[curr - 1] + mem[curr - 2]
        mem = append(mem, ways)
        curr += 1
    }
    return mem[n]
}