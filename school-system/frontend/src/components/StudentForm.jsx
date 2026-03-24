import { useState } from "react";

const emptyForm = {
  firstName: "",
  lastName: "",
  email: "",
  phone: "",
  className: "",
  dateOfBirth: "",
  address: "",
  marks: [
    { subject: "Math", score: 0 },
    { subject: "Science", score: 0 },
    { subject: "English", score: 0 }
  ]
};

export default function StudentForm({ onSubmit }) {
  const [form, setForm] = useState(emptyForm);

  const setField = (key, value) => setForm((prev) => ({ ...prev, [key]: value }));

  const setMark = (subject, score) => {
    setForm((prev) => ({
      ...prev,
      marks: prev.marks.map((m) => (m.subject === subject ? { ...m, score: Number(score) } : m))
    }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    await onSubmit(form);
    setForm(emptyForm);
  };

  return (
    <form className="card form-grid" onSubmit={handleSubmit}>
      <h2>Add Student</h2>
      <input placeholder="First Name" value={form.firstName} onChange={(e) => setField("firstName", e.target.value)} required />
      <input placeholder="Last Name" value={form.lastName} onChange={(e) => setField("lastName", e.target.value)} required />
      <input type="email" placeholder="Email" value={form.email} onChange={(e) => setField("email", e.target.value)} required />
      <input placeholder="Phone" value={form.phone} onChange={(e) => setField("phone", e.target.value)} required />
      <input placeholder="Class (e.g. Class 8A)" value={form.className} onChange={(e) => setField("className", e.target.value)} required />
      <input type="date" value={form.dateOfBirth} onChange={(e) => setField("dateOfBirth", e.target.value)} required />
      <input placeholder="Address" value={form.address} onChange={(e) => setField("address", e.target.value)} required />
      {form.marks.map((m) => (
        <input
          key={m.subject}
          type="number"
          min="0"
          max="100"
          placeholder={`${m.subject} score`}
          value={m.score}
          onChange={(e) => setMark(m.subject, e.target.value)}
          required
        />
      ))}
      <button type="submit">Save Student</button>
    </form>
  );
}
