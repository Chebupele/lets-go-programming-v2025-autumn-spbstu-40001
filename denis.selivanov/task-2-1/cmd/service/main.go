package main

import (
	"fmt"
)

type ComfortTemperature struct {
	minTemp int
	maxTemp int
}

func minimal(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maximal(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (temperature *ComfortTemperature) updateTemperature(sign string, value int) {
	switch sign {
	case "<=":
		temperature.maxTemp = minimal(temperature.maxTemp, value)
	case ">=":
		temperature.minTemp = maximal(temperature.minTemp, value)
	default:
		fmt.Println("Invalid condition")
		return
	}

	if temperature.minTemp > temperature.maxTemp {
		fmt.Println(-1)
	} else {
		fmt.Println(temperature.minTemp)
	}
}

func readInt() int {
	var number int
	_, err := fmt.Scan(&number)
	if err != nil {
		fmt.Println("Invalid input:", err)
		return -1
	}
	return number
}

func processDepartment(employeesCount int) {
	temperature := ComfortTemperature{minTemp: 15, maxTemp: 30}

	for employeeIndex := 0; employeeIndex < employeesCount; employeeIndex++ {
		var conditionSign string
		var conditionValue int

		_, err := fmt.Scan(&conditionSign, &conditionValue)
		if err != nil {
			fmt.Println("Invalid input:", err)
			return
		}

		temperature.updateTemperature(conditionSign, conditionValue)
	}
}

func main() {
	departmentsCount := readInt()
	if departmentsCount <= 0 {
		return
	}

	for departmentIndex := 0; departmentIndex < departmentsCount; departmentIndex++ {
		employeesCount := readInt()
		if employeesCount <= 0 {
			continue
		}

		processDepartment(employeesCount)
	}
}
