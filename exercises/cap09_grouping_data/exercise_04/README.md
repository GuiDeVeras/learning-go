# Exercise 04

- Start with the following slice: `x := []int{42, 43, 44, 45, 46, 47, 48, 49, 50, 51}`.
- Assign the value `52`.
- Assign the values `53`, `54` and `55` using one statement.
- Print the slice.
- Append the following slice to it: `y := []int{56, 57, 58, 59, 60}`
	
	fmt.Println (x);
	
	x = append(x, 53, 54, 55);
	
	fmt.Println (x);
	
	y := []int{56, 57, 58, 59, 60}
	
	x = append(x, y...);
	
	fmt.Println (x);

}
