<template>
    
    <!-- <p>Counter : {{ number }}</p>
    <button @click="increasenumber()">++</button>
    <button @click="decreasenumber()">==</button>

    <div>
        <p>Username :{{ usernameText }}</p>
        <p>Email :{{ EmailText }}</p>
        <input v-model="usernameText"/>
        <input v-model="EmailText"/>
    </div>

    <div>
        <button @click="increasenumber2()">++</button>
    </div> -->
    <!-- <div>
        <p>Ref : Name {{ person.name  }} </p>
        <p>Ref : Age {{ person.age  }} </p>
        <p>Reactive : Name {{ person2.name }}</p>
        <p>Reactive : Age {{ person2.age }}</p>
    </div> -->

    <div>
        <input v-model="answerinput">
        <button @click="checkanswer">Check answer</button>

        <p>Score : {{ score }}</p>
    </div>
</template>


<script setup>
import { reactive, ref } from 'vue'
const person2 = reactive ({name:"Timmy",age:20})
const person= ref({name:"Natty" , age:21})

const answerinput = ref('')
const score = ref(0)
const answer = ref({
  A: 2,
  B: 4,
  C: 6
})

const checkanswer = () => {
    
    if (answerinput.value in answer.value) {
        score.value += answer.value[answerinput.value]
    } else {
        score.value = 0
    }
}

// const number = ref(0)
// const number2 = ref(0)
// const usernameText = ref('')
// const EmailText = ref('')

// const increasenumber = () => {
//   number.value = number.value+1
// }

// const decreasenumber = () => {
//     number.value = number.value-1

//     if (number.value <= 0){
//         number.value = 0
//     }
// }

// const increasenumber2 = () => {
//     number2.value = number2.value+1
//     console.log(number2.value)
// }
</script>