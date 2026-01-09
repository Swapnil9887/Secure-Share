import React, { useState } from "react";
import {
  Box,
  Button,
  Card,
  CardContent,
  TextField,
  Typography,
  Snackbar,
  Alert,
  CircularProgress,
  useTheme,
  useMediaQuery,
} from "@mui/material";
import { Link as RouterLink, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";

const LoginPage: React.FC = () => {
  const { login } = useAuth();
  const navigate = useNavigate();
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(false);

  const handleLogin = async () => {
    setError("");
    setIsLoading(true);

    try {
      await login({ email, password });
    } catch (err: any) {
      setError(
        err.response?.data?.error ||
          "Login failed. Please check your credentials."
      );
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Box
      display="flex"
      justifyContent="center"
      alignItems="center"
      minHeight="100vh"
      bgcolor="background.default"
      p={2}
    >
      <Card sx={{ 
        width: '100%', 
        maxWidth: 400, 
        p: { xs: 2, sm: 3 }, 
        borderRadius: 3 
      }}>
        <CardContent>
          <Typography 
            variant={isMobile ? "h6" : "h5"} 
            mb={3} 
            align="center" 
            fontWeight="bold"
          >
            Login to Secure Share
          </Typography>
          <TextField
            label="Email"
            type="email"
            fullWidth
            margin="normal"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            disabled={isLoading}
            size={isMobile ? "small" : "medium"}
          />
          <TextField
            label="Password"
            type="password"
            fullWidth
            margin="normal"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && !isLoading && handleLogin()}
            disabled={isLoading}
            size={isMobile ? "small" : "medium"}
          />
          <Button
            variant="contained"
            color="primary"
            fullWidth
            size={isMobile ? "medium" : "large"}
            sx={{ mt: 2, py: 1.5 }}
            onClick={handleLogin}
            disabled={isLoading}
          >
            {isLoading ? <CircularProgress size={24} /> : "Login"}
          </Button>
          <Typography mt={2} align="center" variant="body2">
            Don't have an account?{" "}
            <RouterLink to="/register" style={{ textDecoration: "none" }}>
              <Typography
                component="span"
                color="primary"
                sx={{
                  fontWeight: "bold",
                  "&:hover": { textDecoration: "underline" },
                }}
              >
                Register
              </Typography>
            </RouterLink>
          </Typography>
        </CardContent>
      </Card>

      <Snackbar
        open={!!error}
        autoHideDuration={6000}
        onClose={() => setError("")}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
      >
        <Alert severity="error" onClose={() => setError("")}>
          {error}
        </Alert>
      </Snackbar>
    </Box>
  );
};

export default LoginPage;