package main

/*
//var x, y
//var (
//	a int
//	b bool
//)
//var N = "xueji"
//var m, z = 123, "Hello"

//// 常量用作枚举
//const (
//	a = "AAA"
//	b = len(a)
//	c = unsafe.Sizeof(a)
//)

//再看个iota实例
//const (
//	i = 1 << iota // 左移0位，不变 仍为1
//	j = 3 << iota // 左移1位，变为二进制110，即6
//	k             // 左移两位，变为二进制1100，即12
//	l             // 左移3位，变为二进制11000，即24
//)

//// var g int = 20 // 声明一个全局变量
//var a int = 20 // 声明一个全局变量 形参
//
//const Max int = 3 // Go指针数组
//
//// Go语言结构体
//type Books struct {
//	title   string
//	author  string
//	subject string
//	book_id int
//}

// 数组和切片
var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}
*/
//func main() {
//fmt.Println("Hello, World! ^_^")       //Go语言开始学习的第一句
//fmt.Println("Google" + "Runoob")       //字符串连接
//fmt.Println("Google" + " " + "Runoob") //字符串连接1
//var x int = 10                         // 变量声明必须使用空格隔开
//fmt.Println("x = ", x)
//const Pi float64 = 3.1415926535897932846
//fmt.Println("Pi = ", Pi)
//// %d 表示整型数字，%f表示字符串，%s表示字符串，%c表示字符，%t表示布尔型，
////%v表示任意类型，%T表示变量类型
//var stockcode = 123
//var enddate = "2018-01-01"
//var url = "Code=%d&enddate=%s"
//var target_url = fmt.Sprintf(url, stockcode, enddate)
//fmt.Println(target_url)
///*
//	Go 语言的数据类型
//	1.布尔型 bool 	布尔类型的值只有两个：true 和 false。
//	2.整型 int 	Go 语言支持有符号的整型，如 int8、int16、int32、int64。
//	3.无符号整型 uint 	无符号整型有 uint8、uint16、uint32、uint64。
//	4.浮点型 float32、float64
//	5.字符型 rune 	rune 是一个字符，是 int32 的别名。
//	6.字符串型 string
//	7.接口型 interface{}
//	8.指针型 *T
//	9.函数型 func(T) R
//	10.数组型 [N]T
//	11.切片型 []T
//	12.结构体型 struct{F1 T1; F2 T2; ...}
//	13.映射型 map[K]V
//	14.通道型 chan T
//	15.空类型 interface{}
//	16.类型别名
//	17.结构体
//	18.接口
//	19.映射
//*/
//// 变量声明
//var a string = "Runoob" //声明一个变量
//fmt.Println(a)
//var b, c int = 1, 2 // 声明多个变量
//fmt.Println(b, c)
//var d = true //声明一个bool类型的变量并初始化
////var d true
//fmt.Println("d = ", d)
//var e int
//fmt.Println("e = ", e) // 声明一个int类型的变量，默认值为0
//var f bool
//fmt.Println("f = ", f) // 声明一个bool类型的变量，默认值为false
//g := "Runoob Golang"
//fmt.Println("g = ", g) // 声明一个字符串变量
//x := 100
//y := 200
//fmt.Println("x = ", x)
//fmt.Println("y = ", y)
//fmt.Println("x + y = ", x+y)
////fmt.Printf("My " + "name " + "is " + N + "\n")
//fmt.Println("a = ", a, "b = ", b)
//// 常量
//const Length int = 10
//const Width int = 5
//var Area int
//const a, b, c = 1, false, "str" //	多重赋值
//Area = Length * Width
//fmt.Printf("面积是:	%d ", Area)
//println()
//println(a, b, c)
//// 枚举
//println("a = ", a, "b = ", b, "c = ", c)
// iota	的用法
//const (
//	a = iota // 0
//	b        // 1
//	c        //2
//	d = "ha" // 独立值，iota += 1
//	e        // "ha" iota += 1
//	f = 100  // 100
//	g        // 100 iota += 1
//	h = iota // 恢复计数
//	i
//)
//fmt.Println("a = ", a, "b = ", b, "c = ", c, "d = ", d,
//	"e = ", e, "f = ", f, "g = ", g, "h = ", h, "i = ", i)
//fmt.Println("i=", i, "j=", j, "k=", k, "l=", l)
//// 运算符
//var a int = 21
//var b int = 10
//var c int
//
//c = a + b
//fmt.Printf("第一行 - c 的值为 %d \n", c)
//c = a - b
//fmt.Printf("第二行 - c 的值为 %d \n", c)
//c = a * b
//fmt.Printf("第三行 - c 的值为 %d \n", c)
//c = a / b
//fmt.Printf("第四行 - c 的值为 %d \n", c)
//c = a % b
//fmt.Printf("第五行 - c 的值为 %d \n", c)
//a++
//fmt.Printf("第六行 - a 的值为 %d \n", a)
//a = 21 // 为了方便测试，a 这里重新赋值为 21
//a--
//fmt.Printf("第七行 - a 的值为 %d \n", a)
//if a == b {
//	fmt.Printf("第一行 - a 等于 b\n")
//} else {
//	fmt.Printf("第一行 - a 不等于 b\n")
//}
//if a < b {
//	fmt.Printf("第二行 - a 小于 b\n")
//} else {
//	fmt.Printf("第二行 - a 不小于 b\n")
//}
//if a > b {
//	fmt.Printf("第三行 - a 大于 b\n")
//} else {
//	fmt.Printf("第三行 - a 不大于 b\n")
//}
//// Lets change value of a and b
//a = 5
//b = 20
//if a <= b {
//	fmt.Printf("第四行 - a 小于等于 b\n")
//}
//if b >= a {
//	fmt.Printf("第五行 - b 大于等于 a\n")
//}
//// 逻辑运算符
//var a bool = true
//var b bool = false
//if a && b {
//	fmt.Printf("第一行 - 条件为 true\n")
//}
//if a || b {
//	fmt.Printf("第二行 - 条件为 true\n")
//}
//// 修改 a、 b的值
//a = false
//b = true
//if a && b {
//	fmt.Printf("第三行 - 条件为 true\n")
//} else {
//	fmt.Printf("第三行 - 条件为 fasle\n")
//}
//if !(a && b) {
//	fmt.Printf("第四行 - 条件为 true\n")
//}
//位运算符
//& 按位与运算符“&”，一假具假
//| 按位或运算符“|”，一假具真
//^ 按位异或运算符“^”，一假具真，一真具假
//<< 左移运算符“<<”，位移左移 n 位
//>> 右移运算符“>>”，位移右移 n 位
//var a uint = 60 //60 = 0011 1100
//var b uint = 13 //13 = 0000 1101
//var c uint = 0
//
//c = a & b
//fmt.Printf("%d 的 二进制为 %b, %d 的二进制为 %b,  c 的值为%d, %b\n", a, a, b, b, c, c)
//c = a | b
//fmt.Printf("c  = %d = %b = a = %b | b = %b\n", c, c, a, a)
//c = a ^ b
//fmt.Printf("c = %d = %b = a = %b ^ b = %b\n", c, c, a, a)
//c = a << 2
//fmt.Printf("c = %d = %b = a = %d << 2\n", c, c, a)
//c = a >> 2
//fmt.Printf("c = %d = %b = a = %d >> 2\n", c, c, a)
// 赋值运算符
// = 运算符将一个表达式的值赋给一个左值 (变量)
// += 运算符将一个表达式的结果加到左值上
// -= 运算符将一个表达式的结果减去左值
// *= 运算符将一个表达式的结果乘到左值上
// /= 运算符将一个表达式的结果除以左值
// %= 运算符将一个表达式的结果取模左值
// <<= 运算符将一个表达式的结果左移给左值
// >>= 运算符将一个表达式的结果右移给左值
// &= 运算符将一个表达式的结果按位与给左值
// |= 运算符将一个表达式的结果按位或给左值
// ^= 运算符将一个表达式的结果按位
//var a int = 21
//var c int
//
//c = a
//fmt.Printf("c = a = %d = %b \n", a, c)
//c += a
//fmt.Printf("c += a <=> %b += %b -> c = %d \n", c, a, c)
//c -= a
//fmt.Printf("c -= a <=> %b -= %b -> c = %d \n", c, a, c)
//c *= a
//fmt.Printf("c *= a <=> %b *= %b -> c =  %d \n", c, a, c)
//c /= a
//fmt.Printf("c /= a <=> %d /= %d -> c = %d \n", c, a, c)
//c = 200
//c <<= 2
//fmt.Printf("c <<= 2 <=> %b <<= 2 -> c = %b = %d \n", c, c, c)
//c >>= 2
//fmt.Printf("c >>= 2 <=> %d >>= 2 -> c = %b = %d \n", c, c, c)
//c &= 2
//fmt.Printf("c &= 2 <=> %b &= 2 -> c = %b = %d \n", c, c, c)
//c |= 2
//fmt.Printf("c |= 2 <=> %b |= 2 -> c = %b = %d \n", c, c, c)
//c ^= 2
//fmt.Printf("c ^= 2 <=> %b ^= 2 -> c = %b = %d \n", c, c, c)
//	其他运算符
//// & 返回变量存储地址
//// * 指针变量
//var a int = 4
//var b int32
//var c float32
//var ptr *int
//
//// 运算符实例
//fmt.Printf("变量 a 的类型为 %T\n", a)
//fmt.Printf("变量 b 的类型为 %T\n", b)
//fmt.Printf("变量 c 的类型为 %T\n", c)
//
//// & * 运算符实例
//ptr = &a // ptr 获取a 的地址
//fmt.Printf("变量 a 的地址为 %x\n", ptr)
//fmt.Printf("*ptr 的值为 %d\n", *ptr)

//// 运算符的优先级
//var a int = 20
//var b int = 10
//var c int = 15
//var d int = 5
//var e int
//
//e = (a + b) * c / d // 括号优先级最高
//fmt.Printf("(a + b) * c / d 的值为 %d \n", e)
//e = ((a + b) * c) / d
//fmt.Printf("((a + b) * c) / d 的值为：%d\n", e)
//e = a + (b+c)/d
//fmt.Printf("a + (b * c) / d 的值为：%d\n", e)

// 循环
//for true {
//	fmt.Printf("这是无限循环 hello world！！！\n")
//}
//// for 循环
//for i := 1; ; i++ { // 缺少终止条件，无限循环
//	fmt.Printf("这是第 %d 次循环\n", i)
//}
//// 使用range遍历切片或数组
//items := []string{"apple", "orange", "banana"}
//for index, item := range items {
//	fmt.Printf("第 %d 个元素是 %s\n", index, item)
//}
//// 使用外部计数器遍历切片或数组
//items := []string{"apple", "orange", "banana"}
//for i := 0; i < len(items); i++ {
//	fmt.Printf("第 %d 个元素是 %s\n", i, items[i])
//}
////  使用外部计数器模拟while循环
//count := 0
//for {
//	count++ // 每次循环计数器加1
//	fmt.Printf("这是第 %d 次循环\n", count)
//	// 设定终止条件
//	if rand.Intn(10) > 7 {
//		fmt.Printf("终止条件在第 %d 次满足，退出循环\n", count)
//		break
//	}
//}
//// 函数调用
//// 定义局部变量
//var a int = 100
//var b int = 200
//var ret int
//
//// 调用函数并接收返回最大值
//ret = max(a, b)
//fmt.Printf("最大值是： %d\n", ret)

//// 函数返回多个值
//a, b := swap("Google", "Runoob")
//fmt.Printf("%s, %s\n", a, b)

// 变量的作用域
//// 声明局部变量
//var a, b, c int
//
//// 初始化参数
//a = 10
//b = 20
//c = a + b
//fmt.Printf("结果是： a = %d, b = %d, c = %d\n", a, b, c)

//var g int = 10
//fmt.Printf("g 的值为 %d\n", g)
// 形参
//// 局部变量
//var a int = 10
//var b int = 20
//var c int = 0
//
//fmt.Printf("main()函数中： a = %d, b = %d, c = %d\n", a, b, c)
//c = sum(a, b)
//fmt.Printf("main()函数中 c = %d\n", c)
//
//// 数组
//var n [10]int // 定义数组长度为10
//var i, j int
//
//// 数组元素初始化
//for i = 0; i < 10; i++ {
//	n[i] = i + 100 // 设置数组元素值
//}
//
//// 输出每个数组元素的值
//for j = 0; j < 10; j++ {
//	fmt.Printf("Element n[%d] = %d\n", j, n[j])
//}
//// 声明数组 快速初始化数组
//var i, j, k int
//// 声明数组的同时快速初始化数组
//balance := [5]float32{1000.0, 23.0, 5.0, 4.0, 10.0}
//// 输出数组元素
//for i = 0; i < 5; i++ {
//	fmt.Printf("balance [%d] = %f\n", i, balance[i])
//}
//
//balance2 := []float32{1000.0, 203.0, 511.0, 14.0, 0.2}
//// 输出数组中每个元素的值
//for j = 0; j < 5; j++ {
//	fmt.Printf("balance2[%d] =  %f\n", j, balance2[j])
//}
//// 利用索引初始化数组中指定元素的值
//balance3 := [5]float32{1: 999.0, 3: 678.0}
//for k = 0; k < 5; k++ {
//	fmt.Printf("balance3[%d] = %f\n", k, balance3[k])
//}

// 指针
//// 变量在内存中的地址
//var a int = 10
//fmt.Printf("变量的地址：%x\n", &a)
//// 使用指针
//var a int = 20 // 声明实际变量
//var ip *int    //声明指针变量
//ip = &a        // 指针变量的地址
//fmt.Printf("a 变量的地址是：%x\n", &a)
//// 指针变量的存储地址
//fmt.Printf("ip 变量储存的指针地址： %x\n", ip)
//// 访问指针变量的值
//fmt.Printf("*ip 变量的值是：%d\n", *ip)
// Go 空指针
// 当一个指针呢被定义后没有分配到任何变量时，它的值为nil。
//nil指针也称为空指针，nil在概念上和其他语言的null、None、nil、NULL 一样，都指代
//零值或空值。一个指针变量通常缩写为ptr
//var ptr *int
//fmt.Printf("指针变量 ptr 的值为：%x\n", ptr)
// Go指针数组
//a := []int{10, 20, 30, 40, 50}
//var i int
//
//for i = 0; i < len(a); i++ {
//	fmt.Printf("a[%d] = %d\n", i, a[i])
//}

//a := []int{100, 20, 330, 410, 550}
//var i int
//var ptr [Max]*int
//
//for i = 0; i < Max; i++ {
//	ptr[i] = &a[i] // 将数组元素地址赋给指针数组元素
//}
//
//for i = 0; i < Max; i++ {
//	fmt.Printf("a[%d] = %d\n", i, *ptr[i])
//}

// 指向指针的指针
// 一个指针变量存放的是另一个指针变量的地址，称这个变量为指向指针的
//当定义一个只想指针的指针变量时，第一个指针存放第二个指针的地址，第二个指针存放变量的地址
//var a int
//var ptr *int
//var pptr **int
//
//a = 3210
//
//// 指针ptr地址
//ptr = &a
//
//// 指向指针ptr地址
//pptr = &ptr
//
//// 获取pptr的值
//fmt.Printf("变量 a = %d\n", a)
//fmt.Printf("指针变量 *ptr = %d\n", *ptr)
//// 访问指向指针的指针变量值需要使用两个**
//fmt.Printf("指向指针的指针变量 **ptr = %d\n", **pptr)

// Go 语言结构体
//// 创建一个新的结构体
//fmt.Println(Books{"Go 语言", "www.runooob",
//	"Go 语言教程", 6495407})
//
//// 也可以使用key => value 格式
//fmt.Println(Books{title: "Go语言", author: "www.runoob",
//	subject: "Go 语言教程", book_id: 6495407})
//
//// 忽略的字段为0 或 空
//fmt.Println(Books{title: "Go 语言", author: "www.runooob"})
//// 结构体定义、使用
//var Book1 Books // 声明Book1 为Books类型
//var Book2 Books
//
//// Book1 描述
//Book1.title = "C 语言"
//Book1.author = "www.runoob.com"
//Book1.subject = "C 语言教程"
//Book1.book_id = 6495407
//
//// Book2 描述
//Book2.title = "C++ 语言"
//Book2.author = "www.runoob.com"
//Book2.subject = "C++ 语言教程"
//Book2.book_id = 6495700
//
//// 打印 Book1 和 Book2 信息
//fmt.Printf("Book 1 title : %s \n", Book1.title)
//fmt.Printf("Book 1 author : %s \n", Book1.author)
//fmt.Printf("Book 1 subject : %s \n", Book1.subject)
//fmt.Printf("Book 1 book_id : %d \n", Book1.book_id)
//
//fmt.Printf("Book 2 title : %s \n", Book2.title)
//fmt.Printf("Book 2 author : %s \n", Book2.author)
//fmt.Printf("Book 2 subject : %s \n", Book2.subject)
//fmt.Printf("Book 2 book_id : %d \n", Book2.book_id)

//// 结构体作为函数参数
//var Book1 Books // 声明Book1为Books类型
//var Book2 Books
//
//// book1 描述
//Book1.title = "Go 语言"
//Book1.author = "www.runoob.com"
//Book1.subject = "Go 语言教程"
//Book1.book_id = 6495407
//
//// book2 描述
//Book2.title = "C++ 语言"
//Book2.author = "www.runoob.com"
//Book2.subject = "C++ 语言教程"
//Book2.book_id = 6495700
//
//// 打印 Book1 信息
//printBook(Book1)
//// 打印 Book2 信息

//// 结构体指针
//var Book1 Books // 声明 Book1 为Books类型
//var Book2 Books
//
//// book1 描述
//Book1.title = "Go 语言"
//Book1.author = "www.runoob.com"
//Book1.subject = "Go 语言教程"
//Book1.book_id = 6495407
//
//// book2 描述
//Book2.title = "C++ 语言"
//Book2.author = "www.runoob.com"
//Book2.subject = "C++ 语言教程"
//Book2.book_id = 6495700
//
//// 打印 Book1 信息
//printBook(&Book1)
//// 打印 Book2 信息
//printBook(&Book2)
// Go 语言切片
// len() 函数获取切片长度  cap()函数计算切片容量 可以测量切片最大可以达到多少
//var numbers = make([]int, 3, 5) //使用make创建并初始化切片
//
//printSlice(numbers)
// 空(nil)切片
//var numbers []int
//printSlice(numbers)
//
//if numbers == nil {
//	fmt.Printf("切片是空的")
//}
// 切片截取
//// 创建切片
//numbers := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
//printSlice(numbers)
//
//// 打印原始切片
//fmt.Printf("numbers ==", numbers)
//
//// 打印子切片从索引1(包含)到索引4(包含)
//fmt.Printf("numbers[1:4] == ", numbers[1:4])
//
//// 默认下限为0
//fmt.Printf("numbers[:3] == ", numbers[:3])
//
//// 默认上限为切片长度
//fmt.Printf("numbers[4:] == ", numbers[4:])
//numbers1 := make([]int, 0, 3)
//printSlice(numbers1)
//
//// 打印子切片从索引0(包含)到索引2(不包含)
//number2 := numbers[0:2]
//printSlice(number2)
//
//// 打印子切片从索引2(包含)到索引5(不包含)
//number3 := numbers[2:5]
//printSlice(number3)
// append() 函数和 copy() 函数
//var numbers []int
//printSlice(numbers)
//
//// 允许追加空切片
//numbers = append(numbers, 0)
//printSlice(numbers)
//
//// 向切片中添加一个元素
//numbers = append(numbers, 1)
//printSlice(numbers)
//
//// 添加多个元素
//numbers = append(numbers, 2, 3, 4)
//printSlice(numbers)
//
//// 创建切片 numbers1 是 numbers 的子切片
//numbers1 := make([]int, len(numbers), (cap(numbers))*2)
//
//// 拷贝numbers的内容到numbers1
//copy(numbers1, numbers)
//printSlice(numbers1)

// 数组和切片
// 遍历pow切片，i是索引，v是值
//for i, v := range pow {
//	// 输出2的i次放等于v
//	fmt.Printf("2 ** %d次方是：%d\n", i, v)
//}

//// 字符串
//for i, c := range "xueji" {
//	fmt.Println("index: %d, char: %c\n", i, c)
//}
// 映射
// 创建一个空 map， key 是 int 类型，value 是 float32 类型
//map1 := make(map[int]float32)
//
//// 向 map1 中添加 key-value 对
//map1[1] = 1.0
//map1[2] = 2.0
//map1[3] = 3.0
//map1[4] = 4.0
//
//// 遍历 map1，读取 key 和 value
//for key, value := range map1 {
//	// 打印 key 和 value
//	fmt.Printf("key: %d, value: %f\n", key, value)
//}
//// 遍历 map1，只读取 key
//for key := range map1 {
//	//只输出key
//	fmt.Printf("key is： %d\n", key)
//}
//// 遍历 map1，只读取 value
//for _, value := range map1 {
//	// 只输出value
//	fmt.Printf("value is： %f\n", value)
//}

//// 通道(Channel) range 遍历从通道接收的值，直到通道关闭
//ch := make(chan int, 2)
//ch <- 1
//ch <- 2
//close(ch)
//
//for v := range ch {
//	fmt.Printf("value is： %d\n", v)
//}
//// 忽略值
//nums := []int{0, 2, 4, 6, 8}
//for _, v := range nums {
//	// 忽略索引
//	fmt.Println("value: ", v)
//}
//for i := range nums {
//	// 忽略值
//	fmt.Println("index: ", i)
//}
//// 其他 range 遍历其他数据结构
//// 这是我们使用 range 去求一个 slice 的和。使用数组跟这个很类似
//nums := []int{0, 1, 2, 3, 4}
//sum := 0
//for _, v := range nums {
//	sum += v
//}
//fmt.Println("sum: ", sum)
///* 在数组上使用 range 将传入索引和值两个变量。上面那个例子我们不需要使用该元素的序号
////所以我们使用空白符“_”省略了，有时候我们确实需要知道它的索引，那么我们就可以这样写*/
//for i, num := range nums {
//	if num == 3 {
//		fmt.Println("index: ", i)
//	}
//}
//// range 也可以用在 map 的键值对上
//kvs := map[string]string{"a": "apple", "b": "banana"}
//for k, v := range kvs {
//	fmt.Printf("%s -> %s\n", k, v)
//}
//
//// range 也可以用来枚举 Unicode 字符串。第一个参数是字符的索引，第二个参数是字符（Unicode）本身
//for i, c := range "xueji" {
//	fmt.Printf("index: %d, char: %c\n", i, c)
//}
/*
	Go 语言Map(集合)
	Map 是一种无序的键值对的集合。
	Map 最重要的一点是通过 key 来快速检索数据，key 类似于索引，指向数据的值。
	Map 是一种集合， 所以我们可以像迭代数据和切片那样迭代它。不过，Map是无序的，遍历Map时返回
	的键值对的顺序是不确定的。
	在获取Map的值时，如果键不存在，返回该类型的零值，例如int类型的零值是0。string类型的零值时是""。
	Map 是引用类型，如果将一个Map传递给一个函数或赋值给另一个变量，它们都指向同一个底层数据结构，
	因此对Map的修改会影响到所有引用它的变量
	// 定义 Map
	// 使用 make 函数
	map_variable := make(map[KeyType]ValueType, initialCapacity)
	KeyType: map的key的类型
	ValueType: map的value的类型
	initialCapacity: 创建Map时初始的容量，默认值为0.当Map中的键值对数量达到容量时，Map
	会自动扩容。如果不指定initialCapacity，Go语言会根据实际情况选择一个合适的值。
*/
//// 创建和使用map
//var siteMap map[string]string // 创建集合
//siteMap = make(map[string]string)
//
//// 向 map 插入 key - value 对
//siteMap["Google"] = "www.google.com"
//siteMap["Runoob"] = "www.runoob.com"
//siteMap["Taobao"] = "www.taobao.com"
//siteMap["WiKi"] = "https://zh.wikipedia.org/"
//fmt.Printf("website: %s \n", siteMap)
//
//// 使用键输出map值
//for k := range siteMap {
//	fmt.Printf("website is : %s\n", siteMap[k])
//}
//// 查看元素在集合中是否存在
//name, ok := siteMap["Runoob"] // 如果确定是真实的，则存在，否则不存在
//if ok {
//	fmt.Println("Ruoob 的 站点是：", name)
//} else {
//	fmt.Println("Runoob 站点不存在")
//}
//// delete()函数
//// 创建map
//countryCapitalMap := map[string]string{"France": "Paris", "Italy": "罗马", "Japan": "东京", "India": "新德里"}
//fmt.Println("原始地图")
//// 输出国家对应的
//for country := range countryCapitalMap {
//	fmt.Println(country, "首都是", countryCapitalMap[country])
//}
//// 删除元素
//delete(countryCapitalMap, "France")
//fmt.Println("法国被删除")
//fmt.Println("删除法国后的集合：")
//for country := range countryCapitalMap {
//	fmt.Println(country, "首都是", countryCapitalMap[country])
//}
//}

//// 切片截取 | append()函数｜copy()函数
//func printSlice(x []int) {
//	fmt.Printf("len = %d cap = %d slice = %v\n", len(x), cap(x), x)
//}

//// 空(nil)切片
//func printSlice(x []int) {
//	fmt.Printf("len = %d cap = %d slice = %v\n", len(x), cap(x), x)
//}

//// 切片
//func printSlice(x []int) {
//	fmt.Printf("len = %d cap = %d slice = %v\n", len(x), cap(x), x)
//}

//// 结构体指针
//func printBook(book *Books) {
//	fmt.Printf("Book title : %s\n", book.title)
//	fmt.Printf("Book author : %s\n", book.author)
//	fmt.Printf("Book subject : %s\n", book.subject)
//	fmt.Printf("Book book_id : %d\n", book.book_id)
//}

//// 结构体作为函数参数
//func printBook(book Books) {
//	fmt.Printf("Book title : %s\n", book.title)
//	fmt.Printf("Book author : %s\n", book.author)
//	fmt.Printf("Book subject : %s\n", book.subject)
//	fmt.Printf("Book book_id : %d\n", book.book_id)
//}

// // 定义函数 返回两个数中的最大值
//
//	func max(num1, num2 int) int {
//		var result int
//		if num1 > num2 {
//			result = num1
//		} else {
//			result = num2
//		}
//		return result
//	}
//
//// 定义swap函数
//func swap(x, y string) (string, string) {
//	return y, x
//}

// // 定义sum函数
//
//	func sum(a, b int) int {
//		fmt.Printf("sum() 函数中 a = %d\n", a)
//		fmt.Printf("sum() 函数中 b = %d\n", b)
//
//		return a + b
//	}
//func factorial(n int) int {
//	// 基准条件 ；递归的终止条件，防止函数无限调用自身
// // 递归的优缺点：
// 1. 递归的优点：递归函数的简洁性，代码结构清晰，逻辑简单。
// 递归函数天然适合解决可以分解为相似子问题的问题，如树遍历、分治算法等
// 2. 递归的缺点：递归函数会占用栈空间，可能导致栈溢出，尤其是在深度递归中，可能会导致栈溢出。
// 递归代码调试时可能会更困难，尤其是在递归深度较大时

//	if n == 0 {
//		return 1
//	}
//	return n * factorial(n-1) // 递归条件，函数 递归调用自身，用于将问题分解为更小的子问题
//}

//// 斐波那契数列
//func fibonacci(n int) int {
//	if n < 2 {
//		return n
//	}
//	return fibonacci(n-2) + fibonacci(n-1)
//}

//// 求平方根
//// x 为待求的数字，guess 为当前猜测的平方根，prevGuess 为前一个猜测的平方根，epsilon 为精度，即接近平方根的程度
//func sqrtRecurise(x, guess, prevGuess, epsilon float64) float64 {
//	if diff := guess*guess - x; diff < epsilon && -diff < epsilon {
//		return guess
//	}
//
//	newGuess := (guess + x/guess) / 2
//	if newGuess == prevGuess {
//		return newGuess
//	}
//	return sqrtRecurise(x, newGuess, guess, epsilon)
//}
//
//func sqrt(x float64) float64 {
//	return sqrtRecurise(x, 1.0, 0.0, 1e-9)
//}
//func main() {
//	//fmt.Println(factorial(5)) // 输出：计算5! = 120
//	//// 斐波那契数列
//	//var i int
//	//for i = 0; i < 10; i++ {
//	//	fmt.Printf("%d\t", fibonacci(i))
//	//}
//
//	// 求平方根
//	x := 25.0
//	result := sqrt(x)
//	fmt.Printf("%.2f 的平方根是 %.6f\n", x, result)
//}
/*
// // 递归应用之文件目录遍历
//
//	func workDir(dir string, indent string) {
//		entries, err := os.ReadDir(dir)
//		if err != nil {
//			return
//		}
//
//		for _, entry := range entries {
//			fmt.Println(indent, entry.Name())
//			if entry.IsDir() {
//				workDir(filepath.Join(dir, entry.Name()), indent+"  ")
//			}
//		}
//	}
//
//	func main() {
//		workDir(".", "")
//	}
*/
/*
// 类型转换
//func main() {
	//// 数值类型转换
	//var sum int = 17
	//var count int = 5
	//var mean float32
	//mean = float32(sum) / float32(count)
	//fmt.Printf("mean 的值为： %f\n", mean)

	//// 字符类型转换
	//str := "123"
	//num, err := strconv.Atoi(str)
	//if err != nil {
	//	fmt.Println("字符转换错误", err)
	//} else {
	//	fmt.Printf("字符串 '%s'转换为整数为:%d\n", str, num)
	//}

	//// 整数转换为字符串
	//num := 123
	//str := strconv.Itoa(num)
	//fmt.Printf("整数 %d 转换为字符串为：%s\n", num, str)

	//// 字符串转换为浮点数
	//str := "3.14"
	//num, err := strconv.ParseFloat(str, 64)
	//if err != nil {
	//	fmt.Println("转换错误：", err)
	//} else {
	//	fmt.Printf("字符串 '%s' 转为浮点型为 %f\n", str, num)
	//}

	//// 浮点数转换为字符串
	//num := 3.14
	//str := strconv.FormatFloat(num, 'f', 2, 64)
	//fmt.Printf("浮点数 %f 转为字符串'%s' \n", num, str)

	//// 接口类型转换
	//var i interface{} = "Hello, World!"
	//str, ok := i.(string)
	//if ok {
	//	fmt.Printf("'%s' is a string\n", str)
	//} else {
	//	fmt.Println("conversion failed")
	//}
//}
*/
/*
//// 定义一个接口 Writer
//type Writer interface {
//	Write([]byte) (int, error)
//}
//
//// 实现 Writer 接口的结构体 StringWriter
//type StringWriter struct {
//	str string
//}
//
//// 实现 Write 方法
//func (sw *StringWriter) Write(data []byte) (int, error) {
//	sw.str += string(data)
//	return len(data), nil
//}
//
//func main() {
//	// 创建一个 StringWriter 实例并赋值给Writer 接口变量
//	var w Writer = &StringWriter{}
//
//	// 将 Writer 接口类型转换为 StringWriter 类型
//	sw := w.(*StringWriter)
//
//	// 修改 StringWriter 的字段
//	sw.str = "Hello, World!"
//
//	// 打印 StringWriter 的字段值
//	fmt.Println(sw.str)
//}
*/
/*
//// 空接口类型
//func printValue(v interface{}) {
//	switch v := v.(type) {
//	case int:
//		fmt.Println("Interger:", v)
//	case string:
//		fmt.Println("string:", v)
//	default:
//		fmt.Println("Unknow type")
//	}
//}
//
//func main() {
//	printValue(42)
//	printValue("hello")
//	printValue(3.14)
//}
*/

//  Go语言中的接口
// 接口(interface)是Go语言中的一种类型，用于定义行为的集合，它通过描述类型必须实现的方法，规定了
// 类型的行为契约。Go语言提供了另外一种数据类型即接口，它把所有的具有共性的方法定义在一起，任何其他类
// 型只要实现了这些方法就是实现了这个接口。Go的接口设计简单却功能强大，是实现多态和解耦的重要工具。接
// 口可以让我们将不同的类型绑定到一组公共的方法上，从而实现多态和灵活的设计
// Go语言接口的特点
// 隐式实现：Go中没有关键字显式声明某个类型实现了某个接口。
//		    只要一个类型实现了接口要求的所有方法，该类型就自动被认为实现了该接口。
// 接口类型变量：
// 接口变量可以存储实现该接口的任意值
// 接口变量实际上包含了两个部分：
//		动态类型：存储实际的值类型
//		动态值：存储具体的值
// 零值接口：
//		接口的零值是nil
//		一个未初始化的接口变量其值为nil，且不包含任何动态类型或值
// 空接口：
// 定义为interface{}，可以表示任何类型
// 接口的常见用法：
//	多态：不同类型实现同一接口，多闲多态行为
//	解耦：通过接口定义依赖关系，降低模块之间的耦合
//	泛化：使用空接口interface()表示任意类型

// 接口定义和实现
//// 定义接口
//type interface_name interface {
//	method_name1 [return_type]
//	method_name2 [return_type]
//	method_name3 [return_type]
//	...
//	method_namen [return_type]
//}
//// 定义结构体
//type struct_name struct {
//	field1 [field_type]
//	field2 [field_type]
//	...
//	fieldn [field_type]
//}
//
//// 实现接口方法
//func (struct_name_variable struct_name) method_name1() [return_type] {
//	... //方法实现
//}
//func (struct_name_variable struct_name) method_name2() [return_type] {
//	// 方法实现
//}
/*
// 实例 类型通过实现接口要求的所有方法来实现接口
// 定义接口
type Shape interface {
	Area() float64
	Perimeter() float64
}

// 定义结构体
type Circle struct {
	Radius float64
}

// Circle 实现 Shape 接口
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func main() {
	c := Circle{Radius: 5}
	var s Shape = c // 接口变量 s 可以存储 Circle 类型的值
	fmt.Println("Area :", s.Area())
	fmt.Println("Perimeter:", s.Perimeter())
}
*/
/*
// 空接口
// 空接口 interface{} 是Go的特殊接口，表示所有类型的超集
// · 任意类型都实现了空接口
// · 常用语徐亚存储任意类型数据的场景，如范型容器、通用参数等
func printValue(val interface{}) {
	fmt.Printf("Value: %v, Type: %T\n", val, val)
}

func main() {
	printValue(42)
	printValue("Hello")
	printValue(3.14)
	printValue([]int{1, 2, 3})
}
*/
/*
// 类型断言
// 类型断言用于从接口类型中提取其底层值
// 基本语法：
// value := iface.(Type)
// · iface 是接口变量
// · Type 是要断言的具体类型
// 如果类型不匹配，会触发panic
// 类型断言实例
func main() {
	////var i interface{} = "hello"
	//
	////s := i.(string)
	////fmt.Println(s)
	////
	////s, ok := i.(string)
	////fmt.Println(s, ok)
	////
	////f, ok := i.(float64)
	////fmt.Println(f, ok)
	////
	////f = i.(float64) // 触发panic
	////fmt.Println(f)
	//var i interface{} = "hello"
	//str := i.(string) // 类型断言
	//fmt.Println(str)  // 输出hello
	//// 带检查类型断言
	// 为了避免panic，可以使用带检查的类型断言
	// value, ok := iface.(Type)
	// 	· ok 是一个布尔值，表示类型断言是否成功
	//  · 如果类型断言成功，value 将包含断言的值
	//  · 如果类型断言失败，value 将保持其原始值(零值)，ok 将为false
	//// 带检查类型断言实例
	//var i interface{} = "hello"
	//if str, ok := i.(string); ok {
	//	fmt.Println("String:", str)
	//} else {
	//	fmt.Println("Not a string")
	//}

}
*/
/*
// 类型选择
// type switch 是Go中的语法结构，用于根据接口变量的具体类型执行不同的逻辑

func printType(val interface{}) {
	switch v := val.(type) {
	case int:
		fmt.Println("Integer:", v)
	case string:
		fmt.Println("String:", v)
	case float64:
		fmt.Println("Float:", v)
	default:
		fmt.Println("Unknow type")
	}
}

func main() {
	printType(44)
	printType("hello")
	printType(3.14)
	printType([]int{1, 2, 3})
}
*/

/*
// 接口组合
// 接口组合允许多个接口组合成一个新的接口，新的接口将包含组合接口的所有方法
type Reader interface {
	Read() string
}

type Writer interface {
	Write(data string)
}

type ReadWriter interface {
	Reader
	Writer
}

type File struct{}

func (f File) Read() string {
	return "Reading data"
}

func (f File) Write(data string) {
	fmt.Println("Writing data:", data)
}

func main() {
	var rw ReadWriter = File{}
	fmt.Println(rw.Read())
	rw.Write("Hello, Go Language!")
}
*/
/*
// 动态值和动态类型
// 接口变量实际上包含了两部分
// 动态类型：接口变量存储的具体类型
// 动态值：具体类型的值
// 动态值和动态类型示例
//func main() {
//	var i interface{} = 44
//	fmt.Printf("Dynamic type: %T, Dynamic value: %v\n", i, i)
//}
*/
/*
// 接口的零值
// 接口的零值是nil,当接口变量的动态类型和动态值都为nil时，接口变量为nil
// 接口零值 示例
func main() {
	var i interface{}
	fmt.Println(i == nil) // 输出 true
}
*/
/*
// 接口示例1
type Phone interface { // 定义一个接口 phone
	call()
}

type NokiaPhone struct { // 定义一个结构体 NokiaPhone
}

func (nokiaPhone NokiaPhone) call() { // 定义 NokiaPhone 的 call 方法
	fmt.Println("I am Nokia, I can call you!")
}

type IPhone struct { // 创建一个结构体 IPhone
}

func (iphone IPhone) call() { // 定义 IPhone 的 call 方法
	fmt.Println("I am iPhone, I can call you!")
}

func main() {
	var phone Phone // 定义一个接口变量 phone

	phone = new(NokiaPhone) // 给 phone 赋值
	phone.call()

	phone = new(IPhone)
	phone.call()
}
*/
/*
// 接口示例 2
type Shape interface { // 定义一个接口
	area() float64 // 定义一个方法
}

type Rectangle struct { // 创建一个结构体
	width  float64 // 定义结构体的属性
	height float64 // 定义结构体的属性
}

func (r Rectangle) area() float64 { // 定义 Rectangle 的 area 方法
	return r.width * r.height // 返回面积
}

type Circle struct { // 创建一个结构体
	radius float64 // 创建结构体的属性
}

func (c Circle) area() float64 { // 定义 Circle 的 area 方法
	return 3.14 * c.radius * c.radius // 返回面积
}
func main() { // 主函数
	var s Shape                         // 定义一个接口变量 s
	s = Rectangle{width: 10, height: 5} // 给 s 赋值
	fmt.Printf("矩形面积为： %f\n", s.area())

	s = Circle{radius: 3} // 给 s 赋值
	fmt.Printf("圆形面积为：%f\n", s.area())
}
*/
/*
// Go 语言泛型
// · 类型函数：允许你在函数或类型定义中使用一个或多个类型作为参数
// · 类型约束：指定类型参数必须满足的条件，确保在函数内部可以安全地操作这些类型
// 概念			作用											示例
//类型参数	在函数或类型名后声明，表示待定的类型				【T any]
//类型约束	定义类型参数必须满足的条件（支持的操作符或方法）	int, float64, comparable, constraints.Ordered, any
//any 		约束类型参数作为任何类型						[T any]
//comparable 	约束类型参数为科比较的类型					[K comparable]
// 范型允许我们编写不依赖特定数据类型的代码
/*
// 示例
// 处理 int 类型的函数
func MaxInt(a, b int) int {			// 函数参数类型为 int
	if a > b {
		return a
	}
	return b
}

// 处理 float64 类型的函数
func MaxFloat64(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// 一个函数处理多种类型
func Max[T comparable](a, b T) T {
	if a > b {
		return a
	}
	return b
}
*/
// 类型参数声明语法
//func 函数名[T 约束](参数 T) 返回值类型 {
//	//
//}
//
//type 类型名[T 约束] struct {
//	// 	结构体字段
//}

// 约定： 通常使用大写字母：T、K、V、、E
// T：表示类型（Type）
// K：表示键（Key）
// V：表示值（Value）
// E：表示元素（Element）

// any 约束
// any 是空接口interface{}的别名，表示任何类型都可以
// any 约束实例
//func PrintAny[T any](value T) {
//	fmt.Printf("Value： %v, Type: %T\n", value, value)
//}
//
//func main() {
//	// 使用 any约束实例
//	PrintAny(119)
//	PrintAny("hello")
//	PrintAny(3.14)
//	PrintAny(true)
//	PrintAny([]int{1, 2, 3})
//	PrintAny(map[string]int{"one": 1, "two": 2})
//}

//// comparable 约束
//func FindIndex[T comparable](silce []T, target T) int {
//	for i, v := range silce {
//		if v == target {
//			return i
//		}
//	}
//	return -1
//}
//
//// 使用comparable约束实例
//func main() {
//	numbers := []int{1, 2, 3, 4, 5}
//	fmt.Println(FindIndex(numbers, 3))
//
//	names := []string{"Alice", "Bob", "Charlie"}
//	fmt.Println(FindIndex(names, "Bob"))
//}

// 联合约束实例
// 数字类型约束
//type Number interface {
//	int | int8 | int16 | int32 | int64 |
//		uint | uint8 | uint16 | uint32 | uint64 |
//		float32 | float64
//}
//
//func Add[T Number](a, b T) T {
//	return a + b
//}
//
//// 使用联合约束
//func main() {
//	fmt.Println(Add(11, 12))
//	fmt.Println(Add(3.14, 2.06))
//}

// 自定义约束
// 定义自定义约束
//type Stringer interface {
//	String() string
//}
//
//func PrintString[T Stringer](value T) {
//	fmt.Println(value.String())
//}
//
//// 实现自定义类型
//type Person struct {
//	Name string
//	Age  int
//}
//
//func (p Person) String() string {
//	return fmt.Sprintf("%s (%d years old)", p.Name, p.Age)
//}
//
//func main() {
//	person := Person{Name: "Xueji", Age: 28}
//	PrintString(person)
//}
/*
// 通用工具函数
// 交换两个值
func Swap[T any](a, b T) (T, T) {
	return b, a
}

// 判断切片是否包含元素
func Contains[T comparable](slice []T, target T) bool {
	for _, item := range slice {
		if item == target {
			return true
		}
	}
	return false
}

// 去重函数
func Unique[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	result := []T{}

	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

// 使用示例
func main() {
	// Swap示例
	a, b := 11, 22
	fmt.Printf("原始值： a = %d, b = %d\n", a, b)
	a, b = Swap(a, b)
	fmt.Printf("交换后：a = %d, b = %d\n", a, b)

	// Contains 示例
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println(Contains(numbers, 3))

	// Unique 示例
	duplicates := []int{1, 3, 6, 3, 2, 1, 4, 5}
	unique := Unique(duplicates)
	fmt.Println(unique)
}
*/
/*
//	泛型切片
//
// 定义Number类型
type Number interface {
	int | int32 | int64 | float32 | float64
}

// 求切片最大值
func Max[T Number](slice []T) T {
	if len(slice) == 0 {
		var zero T
		return zero
	}

	max := slice[0]
	for _, value := range slice[1:] {
		if value > max {
			max = value
		}
	}
	return max
}

// 求切片的最小值
func Min[T Number](slice []T) T {
	if len(slice) == 0 {
		var zero T
		return zero
	}

	min := slice[0]
	for _, value := range slice[1:] {
		if value < min {
			min = value
		}
	}
	return min
}

// 求切片的平均值
func Average[T Number](slice []T) T {
	if len(slice) == 0 {
		return 0
	}
	var sum T
	for _, value := range slice {
		sum += value
	}
	return float64(sum) / float64(len(slice))
}

// 使用示例
func main() {
	ints := []int{1, 8, 2, 3, 4}
	floats := []float64{1.1, 2.2, 3.3, 4.4, 5.5}

	fmt.Printf("最大值：%d\n", Max(ints))
	fmt.Printf("最小值：%.1f\n", Min(floats))
	fmt.Printf("平均值：%.2f\n", Average(floats))
}
*/
/*
// 泛型结构体
// 泛型实现
type Stack[T any] struct {
	elements []T
}

// 入栈
func (s *Stack[T]) Push(value T) {
	s.elements = append(s.elements, value)
}

// 出栈
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.elements) == 0 {
		var zero T
		return zero, false
	}

	lastIndex := len(s.elements) - 1
	value := s.elements[lastIndex]
	s.elements = s.elements[:lastIndex]
	return value, true
}

// 查看栈元素
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.elements) == 0 {
		var zero T
		return zero, false
	}
	return s.elements[len(s.elements)-1], true
}

// 判断栈是否为空
func (s *Stack[T]) IsEmpty() bool {
	return len(s.elements) == 0
}

// 使用示例
func main() {
	// 整数栈
	intStack := Stack[int]{}
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)

	fmt.Println(intStack.Pop())

	// 字符串栈
	stringStack := Stack[string]{}
	stringStack.Push("Hello")
	stringStack.Push("golang!")

	fmt.Println(stringStack.Pop())
}
*/
/*
// 泛型映射
// 线程安全的泛型映射
type SafeMap[K comparable, V any] struct {
	data  map[K]V
	mutex sync.RWMutex
}

// 创建新的 SafeMap
func NewSafeMap[K comparable, V any]() *SafeMap[K, V] {
	return &SafeMap[K, V]{
		data: make(map[K]V),
	}
}

// 设置键值对
func (m *SafeMap[K, V]) Set(key K, value V) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.data[key] = value
}

// 获取值
func (m *SafeMap[K, V]) Get(key K) (V, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	value, exists := m.data[key]
	return value, exists
}

// 删除键
func (m *SafeMap[K, V]) Delete(key K) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.data, key)
}

// 获取所有键
func (m *SafeMap[K, V]) Keys() []K {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	keys := make([]K, 0, len(m.data))
	for key := range m.data {
		keys = append(keys, key)
	}
	return keys
}

// 使用示例
func main() {
	// 创建字符串到整数的映射
	scores := NewSafeMap[string, int]()
	scores.Set("Hellen", 36)
	scores.Set("Bill", 55)

	if score, exists := scores.Get("Hellen"); exists {
		fmt.Printf("Hellen's score: %d\n", score)
	}
	fmt.Println("Keys:", scores.Keys())
}
*/
// 类型推断
// 无需显示指定类型
//func main() {
//	// 类型推断示例
//	fmt.Println(Max([]int{1, 2, 3}))
//	fmt.Println(Max([]float64{1.1, 2.2, 3.3}))
//
//	// 显示指定类型(有时需要
//	var result int = Max[int]([]int{1, 2, 3})
//	fmt.Println(result)
//}
/*
// 实现泛型过滤器
// 编写一个Filter函数，根据条件过滤切片元素
// 定义Filter函数
//func Filter(slice []int, fn func(int) bool) []int {
//	var result []int
//	for _, v := range slice {
//		if fn(v) {
//			result = append(result, v)
//		}
//	}
//	return result
//}
//
//func main() {
//	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
//
//	// 修复后的代码
//	even := Filter(numbers, func(n int) bool {
//		return n%2 == 0
//	})
//
//	fmt.Println("偶数:", even)
//
//	odd := Filter(numbers, func(n int) bool {
//		return n%2 != 0
//	})
//
//	fmt.Println("奇数:", odd)
//}
*/
// Go 错误处理
// Go语言错误处理主要围绕以下机制展开：
// 1. error接口：标准的错误表示
// 2. 显式返回值：通过函数的返回值返回错误
// 3. 自定义错误：可以通过标准或自定义的方式创建错误
// 4. panic和recover：处理不可恢复的严重错误

// 使用errors包创建错误
//func main() {
//	err := errors.New("This is an error!")
//	fmt.Println(err)
//}
/*
// 显式返回错误
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func main() {
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error: ", err)
	} else {
		fmt.Println("Result:", result)
	}
}
*/
/*
// 自定义错误
type DivideError struct {
	Dividend int
	Divisor  int
}

func (e *DivideError) Error() string {
	return fmt.Sprint("cannot divide %d by %d", e.Dividend, e.Divisor)
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, &DivideError{Dividend: a, Divisor: b}
	}
	return a / b, nil
}

func main() {
	_, err := divide(10, 0)
	if err != nil {
		fmt.Println(err)
	}
}
*/
/*
// fmt包与错误格式化
// %v 默认格式
// %+v 如果支持，显示详细的错误信息
// %s 作为字符串输出

// 定义一个DivideError 结构
type DivideError struct {
	dividee int
	divider int
}

// 实现' error'接口
func (de *DivideError) Error() string {
	strFormat := `
	Cannot proceed, the divider is zero.
	dividee: %d
	divider: 0
`
	return fmt.Sprintf(strFormat, de.dividee)
}

// 定义`int` 类型除法运算的函数
func Divide(varDividee int, varDivider int) (result int, errorMsg string) {
	if varDivider == 0 {
		dData := DivideError{
			dividee: varDividee,
			divider: varDivider,
		}
		errorMsg = dData.Error()
		return
	} else {
		return varDividee / varDivider, ""
	}
}

func main() {
	// 正常情况下
	if result, errorMsg := Divide(100, 10); errorMsg == "" {
		fmt.Println("100 / 10 = ", result)
	}

	// 当除数为零时会返回错误信息
	if _, errorMsg := Divide(100, 0); errorMsg != "" {
		fmt.Println("errorMsg is :", errorMsg)
	}
}
*/
/*
// 使用errors.Is和errors.As
// 从 Go 1.13 开始，errors包引入了errors.Is和errors.As用于处理错误链
// errors.Is检查某个错误是否是特定错误或由该错误包装而成
// var ErrNotFound = errors.New("not found")
//
//	func findItem(id int) error {
//		return fmt.Errorf("database error: %w", ErrNotFound)
//	}
//
//	func main() {
//		err := findItem(12321)
//		if errors.Is(err, ErrNotFound) {
//			fmt.Println("Item not found")
//		} else {
//			fmt.Println("Other error:", err)
//		}
//	}
//
// errors.As 将错误转换为特定类型以便进一步处理
type MyError struct {
	Code int
	Msg  string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("Code: %d, Msg: %s", e.Code, e.Msg)
}

func getError() error {
	return &MyError{Code: 404, Msg: "Not Found"}
}

func main() {
	err := getError()
	var myErr *MyError
	if errors.As(err, &myErr) {
		fmt.Printf("Custom error - Code: %d, Msg: %s\n", myErr.Code, myErr.Msg)
	}
}
*/
/*
//panic 和 recover
//panic：
//	· 导致程序崩溃并输出堆栈信息
//	· 常用语程序无法继续运行的情况
//recover：
//	· 允许程序继续运行，捕获panic，避免程序崩溃
//	· 只能在defer函数中调用

func safeFunction() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recoverd from panic:", r)
		}
	}()
	panic("something went wrong")
}

func main() {
	fmt.Println("Starting program...")
	safeFunction()
	fmt.Println("Program continued after panic")
}
*/

// Go 并发
/*
并发时指程序同时执行多个任务的能力
Go语言支持并发，通过goroutines和channels提供了一种简洁且高效的方式来处理并发
goroutines：
	· Go中的并发执行单位，类似于轻量级的线程。
	· Goroutine的调度由Go运行时管理，用户无需手动分配线程。
	· 使用Go关键字启动Goroutine。
	· Goroutine是非阻塞的，可以高效地运行成千上万个Goroutine。
channel：
	· Go中用于在Goroutine之间通信的机制。
	· 支持同步和数据共享，避免了显式的锁机制
	· 使用chan关键字创建，通过<-操作符发送和接收数据
Schedule(调度器)：
Go的调度器基于GMP模型，调度器会将Goroutine分配到系统线程中执行，并通过M和P的配合高效
管理并发。
	· G：Goroutine
	· M：系统线程(Machine)
	· P：Processor，逻辑处理器
*/
// Go允许使用go语句开启一个新的运行期线程，即goroutine，以一个不同的、新创建的goroutine来执行一个函数。
// 同一个程序中的所有goroutine共享一个地址空间
/*
// 示例
func sayHello() {
	for i := 0; i < 5; i++ {
		fmt.Println("Hello")
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	go sayHello() // 启动Goroutine
	for i := 0; i < 5; i++ {
		fmt.Println("Main")
		time.Sleep(100 * time.Millisecond)
	}
}

*/
// 通道 Channel
// 通道(Channel)是用于Goroutine之间的数据传递
// 通道可用于两个goroutine之间通过一个指定类型的值来同步运行和通讯
// 使用make函数创建一个channel，使用<-操作符发送和接收数据。如果未指定方向，则为双向通道
// 默认情况下，通道是不带缓冲区的。发送端发送数据，同时必须有接收端相应的接收数据。
/*
// ch <- v 把v发送到通道ch
// v := <- ch 接收通道ch的数据，并赋给v
func sum(s []int, c chan int) {
	sum := 0
	for _, v := range s {
		sum += v
	}
	c <- sum // 把sum发送到通道c
}
func main() {
	s := []int{7, 2, 8, -9, 4, 0}
	c := make(chan int)     // 创建一个带缓冲区的通道
	go sum(s[:len(s)/2], c) // 启动两个goroutine
	go sum(s[len(s)/2:], c) //
	x, y := <-c, <-c        // 从通道c中接收

	fmt.Println(x, y, x+y)
}

*/
/*
// 通道缓冲区
// 通道可以设置缓冲区，通过make的第二个参数指定缓冲区大小
// 带缓冲区的通道允许发送端的数据发送和接收端的数据获取处于异步状态，即发送端发送的数据可以放在缓冲区里，
// 可以等待接收端获取数据，而不是立刻需要接收端去获取数据
// 不过由于缓冲区的大小是有限的，所以必须有接收端来接收数据的，否则缓冲区一满，数据发送端就无法再发送数据了
// 注意：
//
//	如果通道不带缓冲区，发送方会阻塞直到通道接收方从通道中接收了值。如果通道带缓冲区，发送发则会阻塞直到发
//	送的值被拷贝到缓冲区内；如果缓冲区已满，则意味着需要等待直到某个接收方获取到一个值。接收方在有值可以接
//	收之前会一直阻塞
func main() {
	//	这里定义了一个可以存储整数类型的带缓冲区通道
	//  缓冲区大小为2
	ch := make(chan int, 2)

	// 因为ch是带缓冲的通道，我们可以同时发送两个数据
	// 而不用立刻需要去同步读数据
	ch <- 1
	ch <- 2

	// 获取这两个数据
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

*/
/*
// 遍历通道与关闭通道
// Go 通过range关键字来实现遍历读取到的数据，类似于数组或切片
func fibonacci(n int, c chan int) {
	x, y := 0, 1 // 初始化两个数
	for i := 0; i < n; i++ {
		c <- x        // 发送x
		x, y = y, x+y // 计算下一个数
	}
	close(c) // 关闭通道
}

func main() {
	c := make(chan int, 10)
	go fibonacci(cap(c), c)
	// range函数遍历每个从通道接收到的数据，因为c在发送完10个数据后就关闭通道，所以这里我们
	// range函数在接收到10个数据之后就结束了。如果上面的C通道不关闭，那么range函数就不会结
	// 束，从二在接收第11个数据的时候就阻塞了。
	for i := range c {
		fmt.Println(i)
	}
}

*/
/*
// select 语句
// select语句使得一个goroutine可以等待多个通信操作。select会阻塞，直到其中的某个case可以继续
// 执行
func fibonacci(c, quit chan int) {
	x, y := 0, 1
	for {
		select {
		case c <- x:
			x, y = y, x+y
		case <-quit:
			fmt.Println("quit")
			return
		}
	}
}

func main() {
	c := make(chan int)
	quit := make(chan int)

	go func() {
		for i := 0; i < 10; i++ {
			fmt.Println(<-c)
		}
		quit <- 0
	}()
	fibonacci(c, quit)
}

*/
/*
// 使用WaitGroup
// sync.WaitGroup 用于多个Goroutine完成
// 同步多个Goroutine ：
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Goroutine完成时调用Done()
	fmt.Printf("Worker %d started\n", id)
	fmt.Printf("Worker %d started\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // 增加计数器
		go worker(i, &wg)
	}
	wg.Wait() // 等待所有Goroutine完成
	fmt.Println("All workers done")
}

*/
/*
// 高级特性
//	Buffered Channel：
		创建有缓冲的channel
		ch := make(chan int, 2)
	Context:
	用于控制Goroutine的生命周期。
		context.WithChannel、context.WithTimeout
	Mutex和RWMutex：
		sync.Mutex提供互斥锁，用于保护共享资源
		var mu sync.Mutex
		mu.Lock()
		// critical section
		mu.Unlock()

*/
/*
并发编程小结：
Go语言通过Goroutine和Channel提供了强大的并发支持，简化了传统线程模型的复杂性。配合调度器和同步工具，
可以轻松实现高性能并发程序。
·	Goroutines 是轻量级线程，使用go关键字启动
·	Channels 是用于Goroutines之间数据传递的机制，使用<-操作符发送和接收数据
·	WaitGroup 用于多个Goroutine完成
·	Mutex 和 RWMutex 用于保护共享资源
·	Select语句用于等待多个channel操作

常见问题：
死锁(Deadlock):
·	所有goroutine之间互相等待对方完成，但没任何数据可用
·	解决：避免无限等待，正确关闭通道

数据竞争(Data Race)：
·	多个goroutine同时访问同一变量
·	解决：使用锁，或者使用并发安全的数据结构
*/
/*
Go语言文件处理
Go语言提供了丰富的标准库来支持文件处理，包括文件的打开、关闭、读取、写入、追加和删除等操作
1.os是核心库：提供底层文件操作（创建、读写、删除等），大多数场景优先使用。
2.io提供通用接口：如Reader/Writer，可与文件、网络等数据源交互
3.bufio优化性能：通过缓冲减少I/O操作次数，适合频繁读写场景
4.ioutil已弃用：Go 1.16后其功能迁移到os和io包
5.path/filepath处理路径：跨平台兼容(Windows/Unix路径分隔符差异)

*/
// 文件创建
// os.Create函数用于创建一个文件，并返回一个*os.File类型的文件对象。创建文件后，我们通常需要调用
// Close方法来关闭文件，以便系统回收资源。
//func main() {
//	// 创建文件，如果文件呢已存在会被截断(清空)
//	file, err := os.Create("test.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	defer file.Close() // 关闭文件
//	log.Println("文件创建成功")
//}

// 文件的打开与关闭
// os.Open函数用于打开一个文件，并返回一个*os.File类型的文件对象。打开文件后，需要用
// Close方法来关闭文件，以便系统回收资源。
//func main() {
//	file, err := os.Open("example.txt")
//	if err != nil {
//		fmt.Println("Error opening file: err")
//		return
//	}
//	defer file.Close()
//	fmt.Println("File opened successfully")
//}

// 文件的读取
// Go语言读取文件包括逐行读取、一次性读取整个文件等，使用bufio包来逐行读取文件
// 使用ioutil包来一次性读取整个文件。

//// 逐行读取文件
//func main() {
//	file, err := os.Open("example.txt")
//	if err != nil {
//		fmt.Println("Error opening file:", err)
//		return
//	}
//	defer file.Close()
//	// 创建一个scanner对象
//	scanner := bufio.NewScanner(file)
//	for scanner.Scan() { // 逐行读取文件内容
//		fmt.Println(scanner.Text) // 打印行内容
//	}
//
//	if err := scanner.Err(); err != nil { // 检查扫描过程中发生的错误
//		fmt.Println("Error reading file:", err)
//	}
//}

//// 一次性读取文件
//func main() {
//	content, err := ioutil.ReadFile("example.txt")
//	if err != nil {
//		fmt.Println("Error reading file: err")
//		return
//	}
//
//	fmt.Println(string(content))
//}

//// 文件的写入
//func main() {
//	// 法 1:直接写入字符串
//	file, err := os.Create("write1.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer file.Close()
//
//	file.WriteString("直接写入字符串\n")
//
//	// 法 2: 使用[]byte写入字节切片
//	data := []byte("使用[]byte写入字节切片\n")
//	file.Write(data)
//
//	// 法 3: 使用fmt.Fprintf格式化写入
//	fmt.Fprint(file, "格式化写入：%d\n", 123)
//}

//// 逐行写入文件
//func main() {
//	file, err := os.Create("output.txt")
//	if err != nil {
//		fmt.Println("Error creating file:", err)
//		return
//	}
//	defer file.Close()
//
//	writer := bufio.NewWriter(file)
//	fmt.Fprintln(writer, "Hello World!")
//	//for i := 0; i < 10; i++ {
//	//	fmt.Fprintln(writer, "Line", i)
//	//}
//
//	writer.Flush() // 确保所有数据都被写入文件
//}

//// 一次行写入文件
//func main() {
//	content := []byte("Hello, World!")
//	err := ioutil.WriteFile("output.txt", content, 0644)
//	if err != nil {
//		fmt.Println("Error writing file:", err)
//		return
//	}
//
//	fmt.Println("File written successfully")
//}

//// 文件的追加写入
//func main() {
//	file, err := os.OpenFile("output.txt", os.O_APPEND|os.O_WRONLY, 0644)
//	if err != nil {
//		fmt.Println("Error opening file:", err)
//		return
//	}
//	defer file.Close()
//
//	if _, err := file.WriteString("Appended text\n"); err != nil {
//		fmt.Println("Error writing to file:", err)
//		return
//	}
//
//	fmt.Println("Text appended successfully")
//}

//// 文件的删除
//func main() {
//	err := os.Remove("output.txt")
//	if err != nil {
//		fmt.Println("Error deleting file:", err)
//		return
//	}
//
//	fmt.Println("File deleted successfully!")
//}

//// 文件信息与操作
//func main() {
//	fileInfo, err := os.Stat("test.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	fmt.Println("文件名：", fileInfo.Name())
//	fmt.Println("文件大小：", fileInfo.Size())
//	fmt.Println("权限:", fileInfo.Mode())
//	fmt.Println("最后修改时间：", fileInfo.ModTime())
//	fmt.Println("是目录么：", fileInfo.IsDir())
//}

// 检查文件是否存在
//func main() {
//	if _, err := os.Stat("test.txt"); os.IsNotExist(err) {
//		fmt.Println("文件不存在")
//	} else {
//		fmt.Println("文件存在")
//	}
//}

//// 检查目录是否存在
//func main() {
//	if _, err := os.Stat("runoob"); os.IsNotExist(err) {
//		fmt.Println("目录不存在")
//	} else {
//		fmt.Println("目录存在")
//	}
//}

//// 重命名和移动文件
//func main() {
//	err := os.Rename("old.txt", "new.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//	log.Println("重命名成功")
//}

//// 创建目录
//func main() {
//	// 创建单个目录
//	err := os.Mkdir("newdir", 0755)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// 递归创建多个目录
//	err = os.MkdirAll("path/to/newdir", 0755)
//	if err != nil {
//		log.Fatal(err)
//	}
//}

//// 读取目录内容
//func main() {
//	entries, err := os.ReadDir(".")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	for _, entry := range entries {
//		info, _ := entry.Info()
//		fmt.Printf("%-20s %8d %v\n",
//			entry.Name(),
//			info.Size(),
//			info.ModTime().Format("2026-02-01 16:32:19"))
//	}
//}

//// 删除目录
//func main() {
//	// 删除空目录
//	err := os.Remove("emptydir")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// 递归删除目录及其内容
//	err = os.RemoveAll("path/to/dir")
//	if err != nil {
//		log.Fatal(err)
//	}
//}

//// 高级文件操作
//// 文件复制
//func main() {
//	srcFile, err := os.Open("source.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer srcFile.Close()
//
//	dstFile, err := os.Create("destination.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	defer dstFile.Close()
//
//	bytesCopied, err := io.Copy(dstFile, srcFile)
//	if err != nil {
//		log.Fatal(err)
//	}
//	log.Printf("复制完成，共复制 %d 字节", bytesCopied)
//}

//// 文件追加
//func main() {
//	file, err := os.OpenFile("log.txt",
//		os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
//	if nil != err {
//		log.Fatal(err)
//	}
//	defer file.Close()
//	if _, err := file.WriteString("新的日志内容\n"); err != nil {
//		log.Fatal(err)
//	}
//}

//// 临时文件和目录
//func main() {
//	// 创建临时文件
//	tmpFile, err := os.CreateTemp("", "example-*.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer os.Remove(tmpFile.Name()) // 删除临时文件
//
//	fmt.Println("临时文件：", tmpFile.Name())
//
//	// 创建临时目录
//	tmpDir, err := os.MkdirTemp("", "example-*")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer os.RemoveAll(tmpDir) // 删除临时目录
//
//	fmt.Println("临时目录：", tmpDir)
//
//}

// 正则表达式
// Go语言的标准库提供了regexp包，用于处理正则表达式
// 1. Compile和MustCompile
// 用于编译正则表达式。Compile返回一个*Regexp对象和一个错误，MustCompile在编译失败时会直接Panic
// 2.MatchString
// 用于判断字符串是否匹配正则表达式
// 3.FindString和FindAllString
// 用于查找匹配正则表达式的字符串,FindString返回第一个匹配的字符串，FindAllString返回所有匹配的字符串
// 4.ReplaceAllString
// 用于替换匹配的字符串
// 5.Split
// 用于将字符串按匹配的子串进行分割
// 正则表达式的基本语法
// 1. . 匹配任意单个字符（换行符除外）
// 2. * 匹配零个或多个前面的字符
// 3. + 匹配一个或多个前面的字符
// 4. ? 匹配零个或一个前面的字符
// 5. [abc] 匹配a、b或c
// 6. [^abc] 匹配除了a、b和c之外的任意字符
// 7. (a|b) 匹配a或b
// 8. \d 匹配数字
// 9. \D 匹配非数字
// 10. \s 匹配空白字符
// 11. \S 匹配非空白字符
// 12. \w 匹配字母、数字和下划线
// 13. \W 匹配非字母、数字和下划线
// 14. ^ 匹配字符串的开头
// 15. $ 匹配字符串的结尾
// 16. .*? 匹配任意字符，但尽可能少匹配
// 17. .+? 匹配任意字符，但尽可能少匹配
// 18. .*+ 匹配任意字符，但尽可能多匹配
// 19. .++ 匹配任意字符，但尽可能多匹配
// 20. .* 匹配任意字符，但尽可能多匹配
/*
//func main() {
//	pattern := `^[a-zA-Z0-9]+$`		// 匹配字母和数字
//	regex := regexp.MustCompile(pattern)
//
//	str := "Hell,Go,123"
//	if regex.MatchString(str) {
//		fmt.Println("字符串匹配正则表达式")
//	} else {
//		fmt.Println("字符串不匹配正则表达式")
//	}
//
//}
*/
/*
func main() {
	pattern := `\d+` // 匹配数字
	regex := regexp.MustCompile(pattern)

	str := "I am Siri, i have 10 years old!"
	matches := regex.FindAllString(str, -1)
	fmt.Println("找到的数字：", matches)
}
*/
/*
func main() {
	pattern := `\s+` // 匹配空白字符
	regex := regexp.MustCompile(pattern)
	str := "Hello   go world"
	result := regex.ReplaceAllString(str, " ")
	fmt.Println("替换后的字符串：", result)
}
*/
/*
//func main() {
//	pattern := `,`                       // 匹配逗号
//	regex := regexp.MustCompile(pattern) // 创建正则表达式对象
//
//	str := "apple, banana, orange"
//	parts := regex.Split(str, -1) // 使用Split方法对字符串进行分割
//	fmt.Println("分割后的字符串:", parts)
//}
*/

/*
在Go语言中，类型断言是一只哦那个用于检查接口值的实际类型的机制。
它允许我们检查接口值是否实现了特定的类型，并获取该类型的值，进行操作。
类型断言通常用于处理接口类型的变量，因为接口变量可以存储任何实现了该接口的具体类型的值
语法：
vale, ok := interfaceValue.(type)
其中：
interfaceValue 是一个接口变量
type ：要检查的实际类型
ok ：一个布尔值，表示接口值是否实现了指定的类型
如果断言成功，value将是interfaceValue的实际值，OK为true，如果断言失败，value将保持其原始值，ok为false
*/
/*
//func main() {
//	var i interface{} = "hello, Goalng!"
//
//	// 尝试将i断言为string类型
//	s, ok := i.(string)
//	if ok {
//		fmt.Println("断言成功：", s)
//	} else {
//		fmt.Println("断言失败")
//	}
//
//	// 尝试将i断言为int类型
//	n, ok := i.(int)
//	if ok {
//		fmt.Println("断言成功：", n)
//	} else {
//		fmt.Println("断言失败")
//	}
//}

*/
/*
//// 类型断言的另一种形式
//func main() {
//	var i interface{} = "Hello, Go World!"
//
//	// 直接断言为string类型
//	s := i.(string)
//	fmt.Println("断言成功：", s)
//
//	// 直接断言为int类型(会触发panic)
//	n := i.(int)
//	fmt.Println("断言成功：", n)
//}
*/

//// 类型断言的常见用途
//func printType(i interface{}) {
//	switch v := i.(type) {
//	case int:
//		fmt.Println("这是一个整数：", v)
//	case string:
//		fmt.Println("这是一个字符串：", v)
//	default:
//		fmt.Println("这是一个未知类型：", v)
//	}
//}
//
//// 从接口中提取具体类型
//func processInterface(i interface{})
//if s, ok := i.(string); ok {
//	fmt.Println("处理字符串:", s)
//} else if n, ok := i.(int); ok {
//	fmt.Println("处理整数:", n)
//} else {
//	fmt.Println("处理未知类型:", i)
//}

// Go继承
// 在面向对象编程中（OOP），继承是一种机制，允许一个类（子类）从另一个类（父类）继承属性和方法。
// 通过继承，子类可以复用父类的代码，并且可以在不修改父类的情况下扩展或修改其行为
// Go语言并不是一种传统的面向对象编程语言，它没有类和计策好难过的概念
// Go使用结构体(struct)和接口(interface)来实现类似的功能
/*
// 组合
// 组合是Go中实现代码复用的主要方式。通过讲一个结构体嵌入到另一个结构体中，子结构体可以“继承”父结构体的字段和方法
// 父结构体
type Animal struct {
	Name string
}

// 父结构体的方法
func (a *Animal) Speak() {
	fmt.Println(a.Name, "says hello!")
}

// 子结构体
type Dog struct {
	Animal // 嵌入父结构体
	Breed  string
}

func main() {
	dog := Dog{
		Animal: Animal{Name: "Buddy"},
		Breed:  "Golden Retriever",
	}

	dog.Speak() // 调用父结构体的方法
	fmt.Println("Breed:", dog.Breed)
}
*/
/*
// 接口 示例
// 定义接口
type Speaker interface {
	Speak()
}

// 父结构体
type Animal struct {
	Name string
}

// 实现接口方法
func (a *Animal) Speak() {
	fmt.Println(a.Name, "says hello!")
}

// 子结构体
type Dog struct {
	Animal
	Breed string
}

func main() {
	var speaker Speaker

	dog := Dog{
		Animal: Animal{Name: "Buddy"},
		Breed:  "Golden Retriever",
	}

	speaker = &dog
	speaker.Speak() // 通过接口调用方法
}
*/
