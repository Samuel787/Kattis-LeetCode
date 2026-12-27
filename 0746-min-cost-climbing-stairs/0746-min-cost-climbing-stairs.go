func minCostClimbingStairs(cost []int) int {
    mem := []int{0, 0}
    for i := 2; i <= len(cost); i++ {
        cost := min(cost[i - 1] + mem[i - 1], cost[i - 2] + mem[i - 2])
        mem = append(mem, cost)
    }
    return mem[len(cost)]
}