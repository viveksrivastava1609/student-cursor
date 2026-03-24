import axios from "axios";

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"
});

export async function fetchStudents() {
  const { data } = await api.get("/api/students");
  return data;
}

export async function fetchClassSummary() {
  const { data } = await api.get("/api/dashboard/class-summary");
  return data;
}

export async function createStudent(payload) {
  const { data } = await api.post("/api/students", payload);
  return data;
}

export async function deleteStudent(id) {
  await api.delete(`/api/students/${id}`);
}
