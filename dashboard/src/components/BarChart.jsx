import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid,
} from "recharts";

function MyBarChart({ hosts }) {
  return (
    <BarChart width={500} height={300} data={hosts}>
      <CartesianGrid strokeDasharray="3 3" />
      <XAxis dataKey="hostname" />

      {/* 👇 Force visible scale */}
      <YAxis domain={[0, 100]} />

      <Tooltip />

      <Bar dataKey="risk_score" fill="#8884d8" />
    </BarChart>
  );
}

export default MyBarChart;