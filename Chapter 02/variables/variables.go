package main

import (
	"fmt"
	"math"
)

// Using var at the package level
var name = "Venkatesh"

var globalVar int = 50 // package-level variable

// This would cause an error:
// age := 30 // Error: shorthand assignment is not allowed at package eve

func main() {
	// Using shorthand := inside a function
	age := 30
	greeting := "Hello, " + name
	println(greeting, "You are", age, "years old.")

	var x int // Declares an integer variable `x` with default value 0
	println("x:", x)

	var a, b, c int = 1, 2, 3
	var z, y = 10, "Hello" // Different types in the same line
	//lets print all the variables
	println(a, b, c, z, y)

	var (
		name       string  = "Alice"
		ageOfAlice int     = 30
		height     float64 = 5.9
	)
	println("name:", name, "age:", ageOfAlice, "height:", height)

	localVar := 20         // local variable
	fmt.Println(globalVar) // Accessible here
	fmt.Println(localVar)  // Accessible here

	const Pi = 3.14159
	const Name string = "GoLang"

	println("Pi:", Pi, " Name:"+Name)

	const Age int = 25
	const PiFloat float64 = 3.14159

	println("Age:", Age, " PiFloat:", PiFloat)

	const Score = 95 // Untyped constant, can be used as int or float64 in expressions
	println("Score:", Score)

	const (
		TaxRate        = 0.07
		DefaultTimeout = 30
	)

	println("TaxRate:", TaxRate, " DefaultTimeout:", DefaultTimeout)

	const PiValue = 3.14159
	var radius float64 = 5

	area := PiValue * radius * radius
	fmt.Println("The area of the circle is:", area)

	var ageSigned int = 25    // Signed integer
	var distance uint32 = 500 // Unsigned integer

	println("ageSigned:", ageSigned, " Distance:", distance)

	var price float32 = 19.99
	var pi float64 = 3.141592653589793

	println("pi:", pi, " price:", price)

	var radiusOfCircle float64 = 7.5
	var areaOfCircle float64 = 3.1415 * radiusOfCircle * radius

	println("radius:", radius, " area:", areaOfCircle)

	var isActive bool = true
	var hasDiscount bool = false
	println("isActive:", isActive, " hasDiscount:", hasDiscount)

	var isAdult bool = age >= 18
	if isAdult {
		fmt.Println("You are an adult.") // This statement gets executed only if the age is above or equal to 18
	}

	var namePerson string = "Alice"
	message := "Welcome to Go programming!"

	println("namePerson:", namePerson, "message:", message)

	var greetingHello string = "Hello"
	fmt.Println("Length:", len(greetingHello)) // Output: Length: 5

	var firstName string = "John"
	var lastName string = "Doe"
	fullName := firstName + " " + lastName
	fmt.Println(fullName) // Output: John Doe

	var i int = 42
	var f float64 = float64(i) // Converts int to float64
	var u uint = uint(i)       // Converts int to uint

	println("i:", i, "f:", f, "u:", u)

	var temperature int = 30
	var tempInFloat float64 = float64(temperature)
	print("tempInFloat:", tempInFloat, "temperature:", tempInFloat)

	var count int          // Default is 0
	var active bool        // Default is false
	var description string // Default is ""
	fmt.Println(count, active, description)

	var z1 complex64 = complex(5, 7)      // complex64 type with real part 5 and imaginary part 7
	var z2 complex128 = complex(2.3, 4.5) // complex128 type with real part 2.3 and imaginary part 4.5
	println("z1:", z1, "z2:", z2)

	zComplex := 3 + 4i // Creates a complex number with real part 3 and imaginary part 4
	println("zComplex:", zComplex)

	zComplexVal := complex(6, -8)  // complex number 6 - 8i
	r := real(zComplexVal)         // r is 6
	imaginary := imag(zComplexVal) // i is -8
	fmt.Println("Real part:", r)
	fmt.Println("Imaginary part:", imaginary)

	z1Sum := 2 + 3i
	z2Sum := 1 + 4i
	sum := z1Sum + z2Sum // Result: 3 + 7i
	println("sum:", sum)

	z1Dif := 5 + 6i
	z2Dif := 3 + 2i
	difference := z1Dif - z2Dif // Result: 2 + 4i
	println("difference:", difference)

	z1Mul := 1 + 2i
	z2Mul := 3 + 4i
	product := z1Mul * z2Mul // Result: -5 + 10i
	println("product:", product)

	z1Div := 5 + 10i
	z2Div := 2 + 4i
	quotient := z1Div / z2Div // Result: 2.5 + 0i
	println("quotient:", quotient)

	zMag := complex(3, 4)
	magnitude := math.Sqrt(math.Pow(real(zMag), 2) + math.Pow(imag(zMag), 2))
	fmt.Println("Magnitude:", magnitude) // Output: 5

	zRealImg := complex(2.5, 3.5)
	fmt.Println("Real part:", real(zRealImg))
	fmt.Println("Imaginary part:", imag(zRealImg))

	var resistance complex128 = complex(4, 0) // Purely real resistance
	var reactance complex128 = complex(0, 3)  // Purely imaginary reactance
	impedance := resistance + reactance       // Combined impedance
	fmt.Println("Impedance:", impedance)

	// Example of combining two signals as complex numbers
	var signal1 complex128 = complex(5, 3)
	var signal2 complex128 = complex(2, 4)
	combinedSignal := signal1 + signal2
	fmt.Println("Combined Signal:", combinedSignal)

}
