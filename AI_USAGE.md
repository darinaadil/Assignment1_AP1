# AI Usage Disclosure

## Tools Used
- **Google Gemini**

## How AI Was Used
1. **Understanding requirements and Go syntax:** Clarified assignment specifications for packages (`library`, `shapes`, `company`, `bank`), interfaces, pointer vs. value receivers, and standard library helpers (`bufio.Reader`, `strings.TrimSpace`, `strconv.ParseFloat`, `math.Sqrt`).
2. **Code structure and implementation guidance:** Reviewed package organization (`main.go` calling `RunMenu()` / `RunDemo()` in separate packages) and verified edge-case error handling (duplicate IDs, borrowing unavailable books, zero/negative amounts, overdraft prevention).
3. **Debugging and verification:** Checked compiler/formatting workflows (`gofmt -w .`, `go vet ./...`) and Git commit steps.

## Author Responsibility
All code was entered, tested locally with `go run .`, verified against edge cases, and reviewed line by line so that every struct, method, and error check can be explained during the Defence Quiz.