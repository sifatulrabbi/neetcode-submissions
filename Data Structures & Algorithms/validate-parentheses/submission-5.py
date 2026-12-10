class Solution:
    def isValid(self, s: str) -> bool:
        if len(s) < 1 or len(s) % 2 != 0:
            return False

        valid = True
        counterpart = {
            "(": ")",
            "{": "}",
            "[": "]",
        }
        matches: list[str] = []
        for p in s:
            if p in "[{(":
                matches.append(counterpart[p])
                print(f"added counterpart for {p} -> {counterpart[p]}")
            elif p in ")}]":
                if len(matches) < 1 or matches.pop() != p:
                    valid = False
                    break

        return valid if len(matches) < 1 else False