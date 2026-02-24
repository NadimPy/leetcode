package leetcode

func runningSum(nums []int) []int {
    var n []int
    for i:=0; i<len(nums); i++{
        var ToAddValue int
        for j:=0 ; j<=i; j++{
           ToAddValue+=nums[j]
            }
        n = append(n,ToAddValue)
    }
    return n
}