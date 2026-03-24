import { useEffect, useState } from "react";
import Dashboard from "./components/Dashboard";
import StudentForm from "./components/StudentForm";
import StudentTable from "./components/StudentTable";
import { createStudent, deleteStudent, fetchClassSummary, fetchStudents } from "./services/api";

export default function App() {
  const [students, setStudents] = useState([]);
  const [summary, setSummary] = useState([]);
  const [loading, setLoading] = useState(true);

  const loadData = async () => {
    setLoading(true);
    const [studentsData, summaryData] = await Promise.all([fetchStudents(), fetchClassSummary()]);
    setStudents(studentsData);
    setSummary(summaryData);
    setLoading(false);
  };

  useEffect(() => {
    loadData();
  }, []);

  const addStudent = async (payload) => {
    await createStudent(payload);
    await loadData();
  };

  const removeStudent = async (id) => {
    await deleteStudent(id);
    await loadData();
  };

  return (
    <main className="layout">
      <header>
        <h1>School System</h1>
        <p>Student personal records, marks, and class performance dashboard.</p>
      </header>
      {loading ? (
        <p>Loading...</p>
      ) : (
        <>
          <Dashboard summaries={summary} />
          <StudentForm onSubmit={addStudent} />
          <StudentTable students={students} onDelete={removeStudent} />
        </>
      )}
    </main>
  );
}
