func kthDistinct(arr []string, k int) string {
    countMap := make(map[string]int)
    for _, val := range(arr) {
        countMap[val] += 1
    }
    count := 0
    for _, val := range(arr) {
        if countMap[val] == 1 {
            count += 1
        }
        if count == k {
            return val
        }
    }
    return ""
}