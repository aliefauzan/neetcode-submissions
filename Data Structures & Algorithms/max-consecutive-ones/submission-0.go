
func findMaxConsecutiveOnes(nums []int) int {
    var highest int
    var temp int

    for i := 0; i < len(nums); i++ {
        if nums[i] == 1 {
            temp++

            if temp > highest {
                highest = temp
            }
        } else {
            temp = 0
        }
    }

    return highest
}
