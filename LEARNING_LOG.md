Go	Java	Python	Note
struct (type TestResult struct {...})	A class with fields only, or a record	A @dataclass	No inheritance in Go; methods are attached separately (Day 4)
Slice ([]TestResult)	ArrayList<TestResult>	list	Grows with append; all items are the same type
Array ([4]int)	int[4]	No direct equivalent (a tuple, roughly)	Fixed size; rarely used directly
Map (map[string]int)	HashMap<String, Integer>	dict	A missing key returns the zero value, not an error or null
Zero value (0, "", false)	Field defaults, but objects are null	No defaults; you must assign	Go has no null for these basic types