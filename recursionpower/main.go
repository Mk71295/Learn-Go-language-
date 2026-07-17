package main
import "fmt"
func RecursionPower(n int , power int) int{
	if power < 0 {
		return 0
	}
	if power ==0{
		return 1
	}
	return n * RecursionPower(n , power -1 ) 
}
func main(){
	fmt.Println(RecursionPower(2,2))
}