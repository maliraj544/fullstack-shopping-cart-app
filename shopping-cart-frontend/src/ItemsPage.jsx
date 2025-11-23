import { useEffect, useState } from "react";

function ItemsPage() {
  const [items, setItems] = useState([]);
  const token = localStorage.getItem("token");

  useEffect(() => {
    fetch("http://localhost:8080/items")
      .then((res) => res.json())
      .then((data) => setItems(data));
  }, []);

  const addToCart = async (itemId) => {
    await fetch("http://localhost:8080/carts", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        token: token,
      },
      body: JSON.stringify({ item_id: itemId }),
    });

    alert("Item added to cart!");
  };

  const checkout = async () => {
    const carts = await fetch("http://localhost:8080/carts").then(res => res.json());
    const myCart = carts[carts.length - 1];

    await fetch("http://localhost:8080/orders", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ cart_id: myCart.id }),
    });

    alert("Order successful!");
  };

  const showCart = async () => {
    const data = await fetch("http://localhost:8080/carts").then(res => res.json());
    alert(JSON.stringify(data));
  };

  const showOrders = async () => {
    const data = await fetch("http://localhost:8080/orders").then(res => res.json());
    alert(JSON.stringify(data));
  };

  return (
    <div style={{ padding: 20 }}>
      <h2>Items List</h2>

      <button onClick={checkout}>Checkout</button>
      <button onClick={showCart} style={{ marginLeft: 10 }}>Cart</button>
      <button onClick={showOrders} style={{ marginLeft: 10 }}>Order History</button>

      <hr />

      {items.map((item) => (
        <div key={item.id} style={{ marginTop: 10 }}>
          <h3>{item.name}</h3>
          <p>₹{item.price}</p>
          <button onClick={() => addToCart(item.id)}>Add to Cart</button>
        </div>
      ))}
    </div>
  );
}

export default ItemsPage;
