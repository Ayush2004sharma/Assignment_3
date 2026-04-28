import { useEffect, useState } from "react";
import PieChart from "./components/PieChart";
import BarChart from "./components/BarChart";

function App() {
  const [hosts, setHosts] = useState([]);
  const [cisResults, setCisResults] = useState([]);
  const [selectedHost, setSelectedHost] = useState("");

  // 🔗 API calls
  const fetchHosts = async () => {
    try {
      const res = await fetch("http://localhost:8080/hosts");
      const data = await res.json();
      setHosts(data);
    } catch (err) {
      console.error("Error fetching hosts:", err);
    }
  };

  const fetchCIS = async (host = "") => {
    try {
      let url = "http://localhost:8080/cis-results";
      if (host) url += `?hostname=${host}`;

      const res = await fetch(url);
      const data = await res.json();
      setCisResults(data.data || []);
    } catch (err) {
      console.error("Error fetching CIS:", err);
    }
  };

  // 📊 Counts
  const getCounts = () => {
    let total = 0,
      pass = 0,
      fail = 0;

    cisResults.forEach((entry) => {
      entry.cis_checks.forEach((check) => {
        total++;
        if (check.status === "PASS") pass++;
        else fail++;
      });
    });

    return { total, pass, fail };
  };

  const counts = getCounts();

  // 🔁 Auto refresh
  useEffect(() => {
    fetchHosts();
    fetchCIS(selectedHost);

    const interval = setInterval(() => {
      fetchHosts();
      fetchCIS(selectedHost);
    }, 5000);

    return () => clearInterval(interval);
  }, [selectedHost]);

  return (
    <div style={{ padding: "20px", fontFamily: "Arial" }}>
      {/* HEADER */}
      <h1 style={{ textAlign: "center" }}>Security Dashboard</h1>

      {/* SUMMARY CARDS */}
      <div style={{ display: "flex", gap: "20px", marginBottom: "30px" }}>
        <div style={cardStyle}>
          <h3>Total Checks</h3>
          <p style={{ fontSize: "24px" }}>{counts.total}</p>
        </div>

        <div style={{ ...cardStyle, color: "green" }}>
          <h3>PASS</h3>
          <p style={{ fontSize: "24px" }}>{counts.pass}</p>
        </div>

        <div style={{ ...cardStyle, color: "red" }}>
          <h3>FAIL</h3>
          <p style={{ fontSize: "24px" }}>{counts.fail}</p>
        </div>
      </div>

      {/* CHARTS */}
      <h2 style={{ textAlign: "center" }}>Analytics</h2>
      <div style={{ display: "flex", gap: "40px", justifyContent: "center", marginBottom: "40px" }}>
        <PieChart pass={counts.pass} fail={counts.fail} />
        <BarChart hosts={hosts} />
      </div>

      {/* FILTER */}
      <h3>Filter by Host</h3>
      <select
        value={selectedHost}
        onChange={(e) => setSelectedHost(e.target.value)}
        style={{ padding: "10px", marginBottom: "20px" }}
      >
        <option value="">All Hosts</option>
        {hosts.map((host, i) => (
          <option key={i} value={host.hostname}>
            {host.hostname}
          </option>
        ))}
      </select>

      {/* HOST TABLE */}
      <h2>Hosts</h2>
      <table border="1" cellPadding="10" style={{ width: "100%", borderCollapse: "collapse" }}>
        <thead>
          <tr>
            <th>Hostname</th>
            <th>Last Seen</th>
            <th>Risk Score</th>
          </tr>
        </thead>

        <tbody>
          {hosts.map((host, index) => (
            <tr key={index}>
              <td>{host.hostname}</td>
              <td>{new Date(host.last_scan || host.timestamp).toLocaleString()}</td>
              <td style={{ color: getRiskColor(host.risk_score) }}>
                {host.risk_score}%
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {/* CIS TABLE */}
      <h2 style={{ marginTop: "40px" }}>CIS Checks</h2>

      <table border="1" cellPadding="10" style={{ width: "100%", borderCollapse: "collapse" }}>
        <thead>
          <tr>
            <th>Hostname</th>
            <th>Check</th>
            <th>Status</th>
            <th>Evidence</th>
          </tr>
        </thead>

        <tbody>
          {cisResults.map((entry, index) =>
            entry.cis_checks.map((check, i) => (
              <tr key={index + "-" + i}>
                <td>{entry.hostname}</td>
                <td>{check.name}</td>

                <td>
                  <span
                    style={{
                      padding: "5px 10px",
                      borderRadius: "5px",
                      background: check.status === "PASS" ? "green" : "red",
                      color: "white",
                      fontWeight: "bold",
                    }}
                  >
                    {check.status}
                  </span>
                </td>

                <td>{check.evidence}</td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
}

// 🎨 Styles
function getRiskColor(score) {
  if (score >= 80) return "green";
  if (score >= 50) return "orange";
  return "red";
}

const cardStyle = {
  flex: 1,
  padding: "20px",
  border: "1px solid #444",
  borderRadius: "10px",
  textAlign: "center",
  background: "#1e1e2f",
};

export default App;