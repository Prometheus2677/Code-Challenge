def reverse(x: int) -> int:
    INT_MAX = 2147483647
    INT_MIN = -2147483648
    
    res = 0
    
    while x != 0:
        digit = int(x % 10)
        
        # Python mod fix for negatives
        if x < 0 and digit > 0:
            digit -= 10
        
        x = (x - digit) // 10
        
        # Overflow check
        if res > INT_MAX // 10 or (res == INT_MAX // 10 and digit > 7):
            return 0
        if res < INT_MIN // 10 or (res == INT_MIN // 10 and digit < -8):
            return 0
        
        res = res * 10 + digit
    
    return res