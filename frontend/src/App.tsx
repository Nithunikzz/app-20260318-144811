# Basic App Component
import React, { useState, useEffect } from 'react';
import './App.css';
function App() {
  const [todos, setTodos] = useState([]);
  useEffect(() => {
    fetch('http://localhost:8080/todos')
     .then(response => response.json())
     .then(data => setTodos(data));
  }, []);
  return (
    <div>
      <h1>Todo List</h1>
      <ul>
        {todos.map(todo => <li key={todo.id}>{todo.text}</li>)}
      </ul>
    </div>
  );
}
export default App;