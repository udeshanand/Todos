
<h1>Todos</h1>

<p>A simple, reliable <strong>Todos</strong> application — create tasks, mark them complete, edit, delete, and filter by status. Built to demonstrate clean architecture, CRUD operations, and user-friendly UX.</p>

<h2>Features</h2>
<ul>
  <li>Create, read, update, delete tasks (CRUD)</li>
  <li>Mark tasks as complete/incomplete</li>
  <li>Responsive UI for desktop and mobile</li>
</ul>

<h2>Tech Stack (example)</h2>
<ul>
  <li>Frontend: HTML, CSS</li>
  <li>Backend : Go / Python </li>
  <li>Database: MySql </li>
  
</ul>

<h2> Project Structure (example)</h2>
<pre><code>todos/
├── static/             # static files (index.html, css)
├── helper/             # backend 
│   ├── routes/sqldb.go  
├── runner.go
</code></pre>

<h2>API Endpoints </h2>
<table>
  <thead>
    <tr><th>Method</th><th>Endpoint</th><th>Description</th></tr>
  </thead>
  <tbody>
    <tr><td>GET</td><td><code>/list</code></td><td>List all todos</td></tr>
    <tr><td>POST</td><td><code>/add</code></td><td>Create a new todo</td></tr>
    <tr><td>PUT</td><td><code>/update</code></td><td>Update a todo</td></tr>
    <tr><td>DELETE</td><td><code>/delete</code></td><td>Delete a todo</td></tr>
  </tbody>
</table>

<h2> Usage Example (Create)</h2>
<pre><code>POST /add
Content-Type: application/json

{
  "title": "Buy groceries",
  "completed": false
}

# Response 201 Created
{
  "id": 1,
  "title": "Buy groceries",
  "completed": false,
  "created_at": "2025-11-05T10:00:00Z"
}
</code></pre>

<h2> Author</h2>
<p><strong>udesh kumar</strong><br>

