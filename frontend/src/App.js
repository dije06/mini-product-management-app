import { useEffect, useState } from 'react';
import './App.css';

function App() {

const [products, setProducts] = useState([])
const [name, setName] = useState("")
const [price, setPrice] = useState(0)
const [stock, setStock] = useState(0)

const fetchProducts = async() => {
  try {
    const res = await fetch("http://localhost:8080/products", {
      method: "GET"
    })
    const data = await res.json()
    setProducts(data)
  } catch (error) {
    setProducts([])
    console.log("Failed to fetch products")
  }
}

const AddProducts = async() => {
  console.log(typeof(price))
    await fetch("http://localhost:8080/products", {
      method: "POST",
      body: JSON.stringify({name, price, stock})
    })
    fetchProducts()
    setName("")
    setPrice(0)
    setStock(0)
}

useEffect(() => {
  fetchProducts()
}, [])

  return (
    <div>
      <h2>Add Product</h2>
      <form name='add-product'>
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder='Enter Name'></input>
          <input value={price} onChange={(e) => setPrice(e.target.value)} placeholder='Enter Price'></input>
          <input value={stock} onChange={(e) => setStock(e.target.value)} placeholder='Enter Stock'></input>
      </form>

          <button onClick={AddProducts}>Add Product</button>

          <ul>
            {Array.isArray(products) ? (
                products.length > 0 ? (
                  products.map((product, index) => (
                    <li key={product.id}>
                        {product.name} -- {product.price} -- {product.stock}
                    </li>
                  ))
                ) : (
                  <h3>
                    Produk Kosong
                  </h3>
                )
            ):(
              <h2>
                Belum ada produk yang ditambahkan
              </h2>
            )}
          </ul>
    </div>
  );
}

export default App;
