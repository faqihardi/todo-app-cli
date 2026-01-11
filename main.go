package main

func main() {
	todos := Todos{}
	todos.add("Belajar Go")
	todos.add("Membuat API Laravel")
	todos.toggle(1)
	todos.print()
	todos.toggle(1)
	todos.print()
}
