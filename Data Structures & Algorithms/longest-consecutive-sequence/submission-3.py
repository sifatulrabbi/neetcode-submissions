class Solution:
    def longestConsecutive(self, nums: list[int]) -> int:
        if len(nums) < 1:
            return 0

        sorted_nums = sorted(nums)
        seq = 1
        curr_steak = 1

        for i, n in enumerate(sorted_nums[: len(sorted_nums) - 1]):
            diff = sorted_nums[i + 1] - n
            if diff != 1 and diff != 0:
                curr_steak = 1
                continue
            curr_steak += diff
            if curr_steak > seq:
                seq = curr_steak

        return seq