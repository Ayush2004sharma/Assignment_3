const express = require("express");
const router = express.Router();

const {
  ingestData,
  getHosts,
  getCISResults,
  getSummary,
  getApps
} = require("../controllers/controller");

// POST
router.post("/ingest", ingestData);

// GET
router.get("/hosts", getHosts);
router.get("/cis-results", getCISResults);
router.get("/summary", getSummary);
router.get("/apps", getApps);

module.exports = router;