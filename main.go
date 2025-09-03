package main

import (
	"fmt"
	"time"
)

//
func entryGuideLines () string {
   text :=`
Welcome to Your Expenses Tracker 
---------------------------------------------------
Choose an option:
1. Add Expense
2. View Expense
3. Delete Expense
4. View Total
5. Exit
	
Enter your option:`

	return text
}  

// Add Expenses

type EXPENSESDATA struct {
	Name string;
	Amount int;
	DateTime string;

}

func addExpensesFunc(expensesData []EXPENSESDATA ) []EXPENSESDATA {
	 var expenseName string;
   var expenseAmount int;
   
   timeStamp := time.Now()

//    Print expense description
 fmt.Print("Enter Expenses Description:")
	fmt.Scanln(&expenseName)
fmt.Print("Enter Amount:")
fmt.Scanln(&expenseAmount)

 
 expensesData = append(expensesData, 
	EXPENSESDATA{Name: expenseName, Amount: expenseAmount, DateTime: timeStamp.Format("02-Jan-2006 03:04PM")})

	fmt.Println("Expense", expenseName, "of", expenseAmount, "has been added succesfully" )

	return expensesData
}

// View Expenses Function
func viewExpensesFunc (expensesData []EXPENSESDATA){

	// loop through the slice
	
	for i := 0; i < len(expensesData); i++ {
	allExpenses :=  fmt.Sprintf("%d.%s - $%d - %s \n", i +1, expensesData[i].Name, expensesData[i].Amount, expensesData[i].DateTime)
		fmt.Print(allExpenses)
	}

}

// Delete Expenses
func deleteExpense(remainedExpenses []EXPENSESDATA) []EXPENSESDATA {

	// Loadd all expenses
   
	viewExpensesFunc(remainedExpenses)

	
	// expense number to be deleted 
	var expenseNumber int;

	fmt.Print("Enter the number of expense you want to delete:")
	fmt.Scanln(&expenseNumber)

	// Deleted ItemName
	deletedExpenseName :=  remainedExpenses[expenseNumber - 1].Name

	//Deleting Expenses 
	remainedExpenses = append(remainedExpenses[:expenseNumber - 1], remainedExpenses[expenseNumber:]...)

	 deletedExpenseMessage := fmt.Sprintf("%s expense deleted", deletedExpenseName)

	fmt.Print(deletedExpenseMessage)
	
	return remainedExpenses
	   
}


// View Total
func viewTotalFunc (allExpenses []EXPENSESDATA){

 total := 0 
 for i := 0; i < len(allExpenses); i++ {
  
    total = total + allExpenses[i].Amount
 }

 fmt.Print("Your total expenses is ", total)

}

func main(){
	allExpenses := []EXPENSESDATA{}
	
	for {
	// Show Menu
	fmt.Print(entryGuideLines())

	// Take Option
	var options int;
	fmt.Scanln(&options)

	
	switch options{
	case 1:
		allExpenses = addExpensesFunc(allExpenses)
	case 2:
        viewExpensesFunc(allExpenses)
	case 3:
	 allExpenses = 	deleteExpense(allExpenses)
	case 4:
     viewTotalFunc(allExpenses)
	case 5:
		fmt.Println("Goodbye, your expenses are saved")
		return
	default:
		fmt.Println("Invalid Input")
	}

	fmt.Println("\n Enter to continue")
	fmt.Scanln()
	
}
}