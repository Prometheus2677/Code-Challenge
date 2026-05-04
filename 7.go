func reverse(x int) int {
    const INT_MAX = 2147483647
    const INT_MIN = -2147483648

    res := 0

    for x != 0 {
        digit := x % 10
        x /= 10

        // Overflow check
        if res > INT_MAX/10 || (res == INT_MAX/10 && digit > 7) {
            return 0
        }
        if res < INT_MIN/10 || (res == INT_MIN/10 && digit < -8) {
            return 0
        }

        res = res*10 + digit
    }

    return res
}