import { PieChart, Pie, Cell, Tooltip, Legend } from "recharts";

function MyPieChart({ pass, fail }) {
  const data = [
    { name: "PASS", value: pass },
    { name: "FAIL", value: fail },
  ];

  const COLORS = ["green", "red"];

  return (
    <PieChart width={300} height={300}>
      <Pie
        data={data}
        cx="50%"
        cy="50%"
        outerRadius={100}
        dataKey="value"
        label
      >
        {data.map((entry, index) => (
          <Cell key={index} fill={COLORS[index]} />
        ))}
      </Pie>
      <Tooltip />
      <Legend />
    </PieChart>
  );
}

export default MyPieChart;