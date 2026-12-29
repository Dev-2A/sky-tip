// Go 파일은 package 이름으로 시작. main 패키지만 실행 파일이 될 수 있음.
package main

import "fmt"

// greeting은 이름을 받아 인사말을 만들어 돌려줌
func greeting(name string) string {
	message := fmt.Sprintf("안녕, %s! Go 준비 완료 💙", name)
	return message
}

// main은 프로그램이 시작되는 곳
func main() {
	fmt.Println(greeting("Dev-2A"))
}
