func fib(n int) int {
    mem := []int{0, 1}
    if n < 2 {
        return mem[n]
    }
    ptr := 2
    for ptr <= n {
        res := mem[ptr - 1] + mem[ptr - 2]
        mem = append(mem, res)
        ptr += 1
    }
    return mem[n]
}