package main
import ("fmt";"os";"lemon/internal/pkg/utils")
func main(){t,_,e:=utils.GenerateToken(1,"admin",0,os.Getenv("APP_JWT_SECRET"),"lemon",72);if e!=nil{panic(e)};fmt.Print(t)}
