const express = require("express");
const app = express();

const apiRoutes = require("./routes/api");
const cors = require("cors");
app.use(cors());
// Middleware
app.use(express.json());

// Routes
app.use("/", apiRoutes);

// Start server
const PORT = 8080;
app.listen(PORT, () => {
  console.log(`Server running on port ${PORT}`);
});