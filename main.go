package main

func main() {
	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprint(w, "Hello ozon \n")
	// })

	// fmt.Println("Server online on localhost:8080")

	// err := http.ListenAndServe(":8080", nil)
	// if err != nil {
	// 	fmt.Println("Error", err)
	// }

}

/*
#random#рандом
// Целое число в диапазоне [min, max]
rand.IntN((max-min)+1) + min
// Дробное число в диапазоне [min, max]
rand.Float64()*(max-min) + min

#Математика
math.Inf(2)      // Положительная бесконечность
math.Floor(x)    // Округление вниз
math.Mod(x, y)   // Остаток от деления
math.Pow(x, y)   // Возведение в степень
math.Sqrt(x)     // Квадратный корень
math.Abs(x)      // Модуль числа

#Преобразование#Transformation
// Float → Int (отбрасывает дробную часть)
int(123.45)
// Int → Float
float64(10)
// Int → String (десятичная)
strconv.Itoa(555)
// Int → String (двоичная)
strconv.FormatInt(int64(i), 2)
// Float → String с форматированием
strconv.FormatFloat(3.1415, 'f', 2, 64) // 'f', 'e', 'g'
// String → Int
strconv.Atoi("123")       // int
strconv.ParseInt("123", 10, 64) // int64
// String → Float
strconv.ParseFloat("3.14", 64)

#Строки
strings.TrimSpace(str)  // Убрать пробелы по краям
strings.ToLower(str)    // В нижний регистр
strings.ToUpper(str)    // В верхний регистр
strings.HasPrefix(s, prefix) // Проверка начала строки
strings.Contains(s, substr)  // Проверка подстроки
strings.Compare(s1, s2)      // Сравнение строк (-1, 0, 1)

// Эффективная конкатенация
var builder strings.Builder
builder.WriteString("Hello")
builder.WriteString(" World")
result := builder.String()

#руны
rune('A')           // Руна (int32)
[]rune("Привет")    // Строка → слайс рун
str[2]              // Байт на позиции (только ASCII!)

#Ввод дданых
// Простой ввод
fmt.Scan(&name)           // Читает до пробела
fmt.Scanln(&name)         // Читает до новой строки
fmt.Scanf("%c", &char)    // Форматированный ввод

// Множественный ввод
fmt.Scanln(&w1, &w2, &w3)
// Чтение целой строки
reader := bufio.NewReader(os.Stdin)
line, _ := reader.ReadString('\n')

// С использованием bufio.Scanner
scanner := bufio.NewScanner(os.Stdin)
scanner.Scan()
input := scanner.Text()

#Ошибки
//Возврат ошибки
errors.New("описание ошибки")

//Оборачивание ошибок
fmt.Errorf("fetch error: %w", err)

// recover() для обработки паники (только в defer)
defer func() {
    if r := recover(); r != nil {
        fmt.Println("Recovered:", r)
    }
}()


#Циклы DRY (Don't Repeat Yourself)
for i:= 0;i<10;i++
got i := range 10 //равносильно, что выше описано


//строки и циклы
	str := "Кукушка"
	for i, r := range str {
		fmt.Println(i, r, string(r)) //выводит байты скок занимает, руну и букву
	}

}


#Массивы
Инициализировать
	var num [5]int
	var num2 = [5]int{}
	var num3 = [...]int{} //не будет заполнено zero-value значением
	num4 := [5]int{}
len(nums) - длинну массива лучще использовать

Для перебора можно стандарт использовать, а можно
for index, value  := range nums{
} // Получим тоже самое, ток проще


#Слайсы
	var slice = []int{5, 3, 1, 2, 5} // простая инициализация
	fmt.Printf("slice: %v, len: %d, cap: %d", slice, len(slice), cap(slice))
	//Немного теории - слайс это структура, который совмещает в себе указатель на массив, длину и капасити (емкость)
	//если мы превышаем капасити, то создается новый массив и копируются все данные в него

	var slice = make([]int, 5, 10) // слайс, длина, капасити
	fmt.Printf("slice: %v, len: %d, cap: %d", slice, len(slice), cap(slice))


	var slice = []int{5, 3, 1, 2, 5}
	subSlice := slice[1:5]

	добавление  в конец:
		slice = append(slice,10)
	добавление в начало:
		value := 1
		slice = append([]int{value}, slice...)
	добавление в середину:
		slice = append(slice[:2], append([]int{3}, slice[2:]...)...)

	удаление в начале:
		slice = slice[1:lenght]

	удаление в конце:
		slice = slice[:lenght-1]
	удаление  в середине:
		slice = append(slice[:index], slice[index+1:]...)

*/
