func merge(nums1 []int, m int, nums2 []int, n int)  {
    // flush all elements to right of nums1 by n
    target := m + n - 1
    for i := m - 1; i >= 0; i-- {
        nums1[target] = nums1[i]
        target -= 1
    }
    // fmt.Println(nums1)

    idx1 := n
    idx2 := 0
    for i := range(m + n) {
        if idx1 == (m + n) {
            // nums1 is exhausted so take element from nums2
            nums1[i] = nums2[idx2]
            idx2 += 1
        } else if idx2 == len(nums2) {
            // nums2 is exhausted so take element from nums1
            nums1[i] = nums1[idx1]
            idx1 += 1
        } else if nums1[idx1] < nums2[idx2] {
            nums1[i] = nums1[idx1]
            idx1 += 1
        } else {
            nums1[i] = nums2[idx2]
            idx2 += 1
        }
        fmt.Printf("%v", nums1)
    }
}