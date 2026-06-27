import { useState } from "react";


type Message = {
  id: number;
  title: string;
  body: string;
  created_at: string;
};

function App() {
  const [text, setText] = useState("");
  const [response, setResponse] = useState("");
  const [list, setList] = useState<Message[]>([]);

  async function handleGet(e){
    e.preventDefault();

    const res = await fetch("http://localhost:8080/api/strings", {
      method: "GET",
      headers:{
        "Content-Type": "application/json",
        
      },
    });

    if (!res.ok) {
      const errorText = await res.text();
      console.error("Server error:", errorText);
      return;
    }

    const data = await res.json()
    setList(data)
  }

  async function handleSubmit(e) {
    e.preventDefault();

    if (!text.trim()) return;

    // Backend call later
    const res = await fetch("http://localhost:8080/api/strings", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ body : text }),
    });

    if (!res.ok) {
    const errorText = await res.text();
    console.error("Server error:", errorText);
    return;
  }
    const data = await res.json();

    setResponse(data.message || "Saved successfully");
    setText("");
  }

  return (
    <div className="min-h-screen flex items-center justify-center text-black">
      <form onSubmit={handleSubmit} className="flex flex-col gap-4 w-80">
        <input
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="Enter something..."
          className="border border-gray-400 rounded px-3 py-2"
        />

        <button
          type="submit"
          className="bg-black text-white rounded px-4 py-2"
        >
          Submit
        </button>

        {response && <p>{response}</p>}
      </form>
      <form onSubmit={handleGet} className="flex flex-col gap-4 w-80">

        <button
          type="submit"
          className="bg-black text-white rounded px-4 py-2"
        >
          Get
        </button>

        <ul>
          {list.map((item) => (
            <li key={item.id}>
              <strong>{item.title}</strong>: {item.body}
            </li>
          ))}
        </ul>
      </form>
    </div>
  );
}

export default App;