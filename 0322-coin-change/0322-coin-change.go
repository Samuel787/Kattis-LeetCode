func coinChange(coins []int, amount int) int {
    mem := make([]int, amount + 1)
    for i := range(len(mem)) {
        mem[i] = amount + 1
    }
    mem[0] = 0

    for _, coin := range(coins) {
        for val := coin; val < amount + 1; val++ {
            mem[val] = min(mem[val], mem[val - coin] + 1)
        }
    }
    if mem[amount] == amount + 1 {
        return - 1
    }
    return mem[amount]
}