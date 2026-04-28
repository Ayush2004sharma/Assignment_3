const fs = require("fs");

const DATA_FILE = "data.json";

// ✅ Read DB (NEW STRUCTURE)
function readData() {
  if (!fs.existsSync(DATA_FILE)) {
    return { hosts: [], scans: [] };
  }

  const raw = fs.readFileSync(DATA_FILE);

  if (!raw.length) {
    return { hosts: [], scans: [] };
  }

  const parsed = JSON.parse(raw);

  // 🔥 fallback if old format
  if (!parsed.scans) {
    return { hosts: [], scans: [] };
  }

  return parsed;
}

// ✅ Write DB
function writeData(data) {
  fs.writeFileSync(DATA_FILE, JSON.stringify(data, null, 2));
}

//
// ✅ POST /ingest
//
exports.ingestData = (req, res) => {
  const { hostname, os, cis_checks, packages, timestamp } = req.body;

  if (!hostname || !os || !cis_checks) {
    return res.status(400).json({ error: "Missing fields" });
  }

  const db = readData();

  // Add host if not exists
  const exists = db.hosts.find(h => h.hostname === hostname);
  if (!exists) {
    db.hosts.push({ hostname, os });
  }

  // Calculate risk score
  let pass = 0;
  cis_checks.forEach(c => {
    if (c.status === "PASS") pass++;
  });

  const risk_score = Math.round((pass / cis_checks.length) * 100);

  // Add scan
  db.scans.push({
    hostname,
    timestamp: timestamp || new Date().toISOString(),
    packages: packages || [],
    cis_checks,
    risk_score
  });

  writeData(db);

  res.json({ message: "Stored successfully" });
};

//
// ✅ GET /hosts (latest per host)
//
exports.getHosts = (req, res) => {
  const db = readData();

  const latestMap = {};

  db.scans.forEach(scan => {
    latestMap[scan.hostname] = scan;
  });

  const result = Object.values(latestMap).map(scan => ({
    hostname: scan.hostname,
    last_scan: scan.timestamp,
    risk_score: scan.risk_score
  }));

  res.json(result);
};
//
// ✅ GET /cis-results (FILTER + PAGINATION)
//
exports.getCISResults = (req, res) => {
  const db = readData();
  const data = db.scans;

  const { hostname, status, from, to, page = 1, limit = 10 } = req.query;

  let results = [];

  data.forEach(entry => {
    if (hostname && entry.hostname !== hostname) return;

    if (from && new Date(entry.timestamp) < new Date(from)) return;
    if (to && new Date(entry.timestamp) > new Date(to)) return;

    let filteredChecks = entry.cis_checks;

    if (status) {
      filteredChecks = entry.cis_checks.filter(
        c => c.status === status
      );
    }

    results.push({
      hostname: entry.hostname,
      timestamp: entry.timestamp,
      cis_checks: filteredChecks,
      risk_score: entry.risk_score
    });
  });

  // Pagination
  const start = (page - 1) * limit;
  const end = start + Number(limit);

  res.json({
    total: results.length,
    page: Number(page),
    limit: Number(limit),
    data: results.slice(start, end)
  });
};

//
// ✅ GET /summary (uses risk score)
//
exports.getSummary = (req, res) => {
  const db = readData();

  const summary = db.scans.map(scan => ({
    hostname: scan.hostname,
    timestamp: scan.timestamp,
    risk_score: scan.risk_score,
    total_checks: scan.cis_checks.length
  }));

  res.json(summary);
};

exports.getApps = (req, res) => {
  const db = readData();

  const apps = db.scans.map(scan => ({
    hostname: scan.hostname,
    timestamp: scan.timestamp,
    packages: scan.packages
  }));

  res.json(apps);
};