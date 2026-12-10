class Solution:
    def hasDuplicate(self, nums: List[int]) -> bool:
        table: Dict[int, int] = {}
        for n in nums:
            if table.get(n) != None:
                return True
            else:
                table[n] = n
        return False