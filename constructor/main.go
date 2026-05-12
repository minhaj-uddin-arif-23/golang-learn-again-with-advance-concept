package main

import "fmt"

type user struct {
	name string
	age int
	role string
}

// constuctor func need to [validation, 0 value set , buisness logic]

func main()  {
	
	newUser := func (name string, age int,role string ) user  {
		if age <= 0 {
			age = 18 
		}

		return user{
			name:name,
			age:age,
			role : role,
		}
		
	}
	arif := newUser("arif",-9,"student")
	fmt.Println(arif)

}