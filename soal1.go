package main
import "fmt"

func main () {
	var i, n, hari, commit int
	var totalCommit, streak int
	
	fmt.Scan(&hari, &commit)
	totalCommit = 0
	streak = 0
	hari = 0
	
	for i = 0; i < n; i++ {
		totalCommit = totalCommit + commit
	if commit > 0 {
		hari = hari + 1
	 } else if hari > streak {
		streak = hari
	 } else {
		hari = 0
	 }
	}
	fmt.Println(totalCommit, streak)
}