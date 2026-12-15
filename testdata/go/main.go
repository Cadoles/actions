// Command hello is the module the ci-go workflow runs against in its own CI.
package main

import "fmt"

func greeting(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}

func main() {
	fmt.Println(greeting("Cadoles"))
}
