export default function Dashboard({ summaries }) {
  return (
    <div className="card">
      <h2>Class-wise Dashboard</h2>
      <div className="summary-grid">
        {summaries.map((item) => (
          <div key={item.className} className="summary-item">
            <h3>{item.className}</h3>
            <p>Students: <strong>{item.studentCount}</strong></p>
            <p>Class Average: <strong>{item.classAverage.toFixed(1)}</strong></p>
            <p>Top Student: <strong>{item.topStudentName}</strong></p>
            <p>Top Score: <strong>{item.topStudentScore.toFixed(1)}</strong></p>
          </div>
        ))}
        {summaries.length === 0 && <p>No class data available.</p>}
      </div>
    </div>
  );
}
