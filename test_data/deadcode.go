package main

func deadCodeExample() {
	return
	println("This code is unreachable") // Dead code
}

func breakExample() {
	for i := 0; i < 10; i++ {
		if i == 5 {
			break
			println("Never executed") // Dead code
		}
	}
}

func validCode() {
	if true {
		return
	}
	println("This is reachable")
}
