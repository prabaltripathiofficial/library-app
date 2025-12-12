"use client"

import { useEffect, useState } from "react";


interface Book {
  id : number,
  title: string,
  stock: number
}


export default function Home(){
  const [books, setBooks] = useState<Book[]>([]);

  useEffect(()=>{
     fetchBooks();
  }, [])

  const fetchBooks = () =>{
    fetch("http://localhost:8080/books")
    .then((res)=> res.json())
    .then((data)=> setBooks(data))
    .catch((err)=> console.error(err))
  };


  const handleBorrow = async (id: number) =>{
    const res = await fetch (`http://localhost:8080/books/${id}/borrow`, {
      method : "POST",
    })
    if (res.ok){
      fetchBooks();
    } else{
      const err = await res.json()
      alert ("Error:" + err.error)
    }
  };


  return(
    <>
    <div>
      <h1>Library System</h1>
    </div>

    <div>
      {books.map((book)=>(
        <div key={book.id}>
          <div>
            <h2>{book.title}</h2>
            <p>Stock:{book.stock}</p>
          </div>
          <button onClick={()=> handleBorrow(book.id)}>Borrow me</button>
        </div>
      ))}
    </div>
    </>
  )
}