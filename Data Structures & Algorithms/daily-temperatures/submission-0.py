class Solution:
    def dailyTemperatures(self, temperatures: List[int]) -> List[int]:
        arr: list[int] = []
        for i, cur_temp in enumerate(temperatures):
            arr.append(0)
            for j, next_temp in enumerate(temperatures):
                if j <= i:
                    continue
                if next_temp > cur_temp:
                    arr[i] = j - i
                    break
        return arr