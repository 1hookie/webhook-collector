package main

func decode(in <-chan string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)

		for msg := range in {
			out <- "decode: " + msg
		}
	}()

	return out
}

func logStep(in <-chan string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)

		for msg := range in {
			out <- "log: " + msg
		}
	}()

	return out
}

func store(in <-chan string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)

		for msg := range in {
			out <- "store: " + msg
		}
	}()

	return out
}

// func main() {
// 	ch := make(chan string)

// 	go func() {
// 		defer close(ch)

// 		for i := range 5 {
// 			i++
// 			ch <- fmt.Sprintf("message %d", i)
// 		}
// 	}()

// 	decoded := decode(ch)
// 	logged := logStep(decoded)
// 	stored := store(logged)

// 	for msg := range stored {
// 		fmt.Println(msg)
// 	}

// }
