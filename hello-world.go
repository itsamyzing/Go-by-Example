package main //every runnable Go program starts with this, it's what makes "go build" 
            //produce an actual executable


import "fmt" //"fmt" = format package, needed just to print things to the screen

func main() { //Go always starts running from here, this is the required entry point
    fmt.Println("hello world") //Prints "hello world" to the screen, then adds a newline at the end
}                               // Prinln - prints the line and adds a newline at the end
                                // Print - prints the line but does NOT add a newline at the end

// --- Running vs Building ---

// go run hello-world.go
// This COMPILES the code into a temporary program AND runs it immediately,
// then deletes the temporary file afterward.
// Use this while you're just testing/learning, quick, no extra files left behind.

// go build hello-world.go
// This COMPILES the code into a real, standalone file (e.g. "hello-world")
// but does NOT run it. Nothing prints yet, you just get the executable.

// ./hello-world
// This RUNS the file you just built in the step above.
// The "./" means "look in this current folder" for the file.