// — Опишите функцию, которая имитирует огородника, который удобряет и поливает определённую область огромного ботанического сада
// — Каждый огородник удобряет и поливает свою область какое-то случайное количество времени (500ms - 1000ms)
// — При этом количество огородников тоже случайное, ведь какая-то почва ещё могла не просохнуть до конца
// и не нуждаться в поливе на настоящий момент
// — Запустите в отдельных горутинах случайное количество огородников,
// дождитесь выполнения каждого (никаких time.Sleep для ожидания огородников),
// после чего в main-горутине выведите на экран информацию об окончании выполнения программы.
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/k0kubun/pp/v3"
)
func main(){
	TimeNow := time.Now()
	wg:=&sync.WaitGroup{}
	
	numberOfFarmers1:=rand.Intn(10)
	numberOfFarmers2:=rand.Intn(10)
	numberOfFarmers3:=rand.Intn(10)
	wg.Add(1)
	go farm(numberOfFarmers1,wg)
	
	wg.Add(1)
	go farm(numberOfFarmers2,wg)
	wg.Add(1)
	go farm(numberOfFarmers3,wg)

	wg.Wait()

	timeAfter:=time.Since(TimeNow)

	fmt.Println("Общее время работы огородников составляет", timeAfter ,"секунд")

	fmt.Println("Программа завершена, сегодня поличать и удобрять ничего не нужно")
}

func farm(n int, wg *sync.WaitGroup){
	defer wg.Done()
	pp.Println("Сегодня в поле высшло",n,"огородников, они поливают и удобряют свои ботанические сады")
	for i:=1;i<=n;i++{
		pp.Println("Я огородник",i,"я поливаю и удобряю свой ботанический сад")
		
	min:=500
	max:=1000
	needTime:=min+rand.Intn(max-min+1)
	time.Sleep(time.Duration(needTime) * time.Millisecond)//Приостанавливает выполнение текущей горутины ровно на needTime миллисекунд.
	fmt.Println("Сегодня мне потребовалось",needTime,"секунд, чтобы удобрить и полить огород ")
	}
	
}