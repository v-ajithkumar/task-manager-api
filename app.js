const $ = (id) => document.getElementById(id);
const LIMIT = 10;
let session = JSON.parse(sessionStorage.getItem("session") || "null");
let page = 1;
let editingId = null; // null means we are creating a new task

const isAdmin = () => session.role === "admin";

function showMessage(text, ok = false) {
  $("message").textContent = text;
  $("message").className = ok ? "ok" : "";
}

// One function for every API call
async function api(method, url, body) {
  const headers = { "Content-Type": "application/json" };
  if (session) headers.Authorization = "Bearer " + session.token;
  const res = await fetch(url, { method, headers, body: body && JSON.stringify(body) });
  const json = await res.json().catch(() => ({}));
  if (!res.ok) {
    if (res.status === 401 && session) logout();
    throw new Error(json.message || "Request failed (" + res.status + ")");
  }
  return json.data;
}

// Runs an action and shows any error on the page
async function run(action) {
  showMessage("");
  try { await action(); } catch (err) { showMessage(err.message); }
}

function logout() {
  session = null;
  sessionStorage.removeItem("session");
  render();
}

function render() {
  $("loginForm").hidden = !!session;
  $("app").hidden = !session;
  if (!session) return;
  $("who").textContent = session.name + " (" + session.role + ")";
  $("userBox").hidden = !isAdmin();
  resetForm();
  run(loadTasks);
}

// Admin sees all fields. A user can change only status and priority.
function resetForm() {
  editingId = null;
  $("taskForm").reset();
  $("taskForm").hidden = !isAdmin();
  $("formTitle").textContent = "New task";
  $("cancel").hidden = true;
  setFields();
}

function setFields() {
  document.querySelectorAll("#taskForm .admin").forEach((label) => {
    // the API cannot reassign a task, so hide that field while editing
    const hide = !isAdmin() || (label.id === "assignField" && editingId !== null);
    label.hidden = hide;
    label.querySelector("input, textarea").disabled = hide;
  });
}

async function loadTasks() {
  const tasks = (await api("GET", `/tasks?page=${page}&limit=${LIMIT}`)) || [];
  $("tasks").replaceChildren(...tasks.map(taskCard));
  if (!tasks.length) $("tasks").append(element("p", "No tasks here."));
  $("page").textContent = "Page " + page;
  $("prev").disabled = page === 1;
  $("next").disabled = tasks.length < LIMIT;
}

// textContent (not innerHTML) so task text can never run as script
function element(tag, text, className = "") {
  const el = document.createElement(tag);
  el.textContent = text;
  el.className = className;
  return el;
}

function taskCard(task) {
  const card = element("div", "", "card");
  const due = task.due_date ? task.due_date.slice(0, 16).replace("T", " ") : "none";
  card.append(
    element("h3", task.title),
    element("p", task.description || ""),
    element("p", `#${task.task_id} · ${task.status.status.replace("_", " ")} · ${task.priority.priority} priority · due ${due} · user ${task.assigned_to}`, "meta")
  );

  const edit = element("button", "Edit", "secondary");
  edit.onclick = () => startEdit(task);
  card.append(edit);

  if (isAdmin()) {
    const del = element("button", "Delete", "danger");
    del.onclick = () => {
      if (!confirm("Delete this task?")) return;
      run(async () => {
        await api("DELETE", "/tasks/" + task.task_id);
        resetForm();
        await loadTasks();
      });
    };
    card.append(" ", del);
  }
  return card;
}

function startEdit(task) {
  editingId = task.task_id;
  const f = $("taskForm").elements;
  f.title.value = task.title;
  f.description.value = task.description || "";
  f.status.value = task.status.status;
  f.priority.value = task.priority.priority;
  f.dueDate.value = task.due_date ? task.due_date.slice(0, 16) : "";
  $("formTitle").textContent = "Edit task #" + task.task_id;
  $("taskForm").hidden = false;
  $("cancel").hidden = false;
  setFields();
  $("taskForm").scrollIntoView();
}

$("loginForm").onsubmit = (e) => {
  e.preventDefault();
  const form = e.target;
  run(async () => {
    const data = await api("POST", "/auth/login", Object.fromEntries(new FormData(form)));
    session = { token: data.token, name: data.user.name, role: data.user.role.roleName };
    sessionStorage.setItem("session", JSON.stringify(session));
    form.reset();
    page = 1;
    render();
  });
};

$("taskForm").onsubmit = (e) => {
  e.preventDefault();
  // disabled inputs are left out of FormData automatically
  const body = Object.fromEntries(new FormData(e.target));
  if (body.dueDate) body.dueDate += ":00Z"; // the API expects RFC3339
  run(async () => {
    if (editingId === null) await api("POST", "/tasks", body);
    else await api("PUT", "/tasks/" + editingId, body);
    resetForm();
    await loadTasks();
    showMessage("Task saved", true);
  });
};

$("userForm").onsubmit = (e) => {
  e.preventDefault();
  const form = e.target;
  run(async () => {
    await api("POST", "/auth/signup", Object.fromEntries(new FormData(form)));
    form.reset();
    showMessage("User created", true);
  });
};

$("logout").onclick = logout;
$("cancel").onclick = resetForm;
$("prev").onclick = () => { page--; run(loadTasks); };
$("next").onclick = () => { page++; run(loadTasks); };

render();
