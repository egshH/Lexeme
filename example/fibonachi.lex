const fib = fn(n) {
	if (n <= 1) { return n }
	else { return fib(n-1) + fib(n-2) }
}

print("Type a number (not too large): ")
let input = scanln()
let n = atoi(input)

println(fib(n))
