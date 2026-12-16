type MyQueue struct {
    inStack []int
    outStack []int
}


func Constructor() MyQueue {
    return MyQueue {}
}

// transfer elemnts from inStack to outStack
func (this *MyQueue) transfer() {
    if len(this.outStack) == 0 {
        for len(this.inStack) > 0 {
            top := this.inStack[len(this.inStack) - 1]
            this.outStack = append(this.outStack, top)
            this.inStack = this.inStack[0:len(this.inStack) - 1]
        }
    }
}


func (this *MyQueue) Push(x int)  {
    this.inStack = append(this.inStack, x)
}


func (this *MyQueue) Pop() int {
    if len(this.outStack) > 0 {
        result := this.outStack[len(this.outStack) - 1]
        this.outStack = this.outStack[0: len(this.outStack) - 1]
        return result
    }
    if len(this.inStack) > 0 {
        this.transfer()
        return this.Pop()
    }
    return -1
}


func (this *MyQueue) Peek() int {
    if len(this.outStack) > 0 {
        result := this.outStack[len(this.outStack) - 1]
        return result
    }
    if len(this.inStack) > 0 {
        this.transfer()
        return this.Peek()
    }
    return -1
}


func (this *MyQueue) Empty() bool {
    return len(this.inStack) == 0 && len(this.outStack) == 0
}


/**
 * Your MyQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param_2 := obj.Pop();
 * param_3 := obj.Peek();
 * param_4 := obj.Empty();
 */