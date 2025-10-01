package main

import "fmt"
func main() {
for i:=1; i <= 5; i++{
    for j:= 1; j<=5-i; j++{
        fmt.Print(" ")
           }
        for  s:= 1; s <=i; s=s+1 {
        fmt.Printf(" %d",s)
            
            
        }

 
            fmt.Println()

}
for n:=5; n >= 1; n--{
    for j:= 1; j<=6-n; j++{
        fmt.Print(" ")
           }
        for  s:= 1; s <=n*2-1; s++ {
            fmt.Print("*")
            
        }

 
            fmt.Println()

}



    


}
