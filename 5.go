package main

import"fmt"

func main(){
	var i int
	var n,r,total,streak,max int
	
	total = 0
	streak = 0
	
	fmt.Scan(&n)
	
	for i=1;i<=n;i++{
		fmt.Scan(&r)
		total = total+r
		if r > 0 {
			streak = streak + 1
			if streak > max{
				max= streak
			}
		}else{
			streak=0
		}
	}
	fmt.Print(total, max)
}