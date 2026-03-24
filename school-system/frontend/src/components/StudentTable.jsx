function average(marks = []) {
  if (!marks.length) return 0;
  return marks.reduce((sum, m) => sum + m.score, 0) / marks.length;
}

export default function StudentTable({ students, onDelete }) {
  return (
    <div className="card">
      <h2>Students</h2>
      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Class</th>
              <th>Email</th>
              <th>Phone</th>
              <th>Average</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {students.map((student) => (
              <tr key={student.id}>
                <td>{student.firstName} {student.lastName}</td>
                <td>{student.className}</td>
                <td>{student.email}</td>
                <td>{student.phone}</td>
                <td>{average(student.marks).toFixed(1)}</td>
                <td>
                  <button className="danger" onClick={() => onDelete(student.id)}>Delete</button>
                </td>
              </tr>
            ))}
            {students.length === 0 && (
              <tr>
                <td colSpan={6}>No students yet.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
