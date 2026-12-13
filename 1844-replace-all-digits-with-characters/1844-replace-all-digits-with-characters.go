func replaceDigits(s string) string {
    
    var chars []byte
    for i := 0; i < len(s); i++ {
        if i % 2 == 0 {
            chars = append(chars, s[i])
        } else {
            chars = append(chars, s[i - 1] + s[i] - '0')
        }
    }
    return string(chars)
}