// src/theme.ts
import { createTheme } from "@mui/material/styles";
import type { PaletteMode } from "@mui/material";

const getDesignTokens = (mode: PaletteMode) => ({
  palette: {
    mode,
    ...(mode === "light"
      ? {
          primary: {
            main: "#2575fc",
            light: "#6d7efc",
            dark: "#004cb8",
            contrastText: "#ffffff",
          },
          secondary: {
            main: "#6a11cb",
            light: "#9e47ff",
            dark: "#30009a",
            contrastText: "#ffffff",
          },
          error: { main: "#f44336" },
          warning: { main: "#ff9800" },
          info: { main: "#2196f3" },
          success: { main: "#4caf50" },
          background: {
            default: "#f8f9fa",
            paper: "#ffffff",
          },
          text: {
            primary: "#343a40",
            secondary: "#6c757d",
          },
        }
      : {
          primary: {
            main: "#4dabf5",
            light: "#80c1f7",
            dark: "#1a77c2",
            contrastText: "#000000",
          },
          secondary: {
            main: "#b39ddb",
            light: "#e6ceff",
            dark: "#836fa9",
            contrastText: "#000000",
          },
          error: { main: "#f44336" },
          warning: { main: "#ff9800" },
          info: { main: "#2196f3" },
          success: { main: "#4caf50" },
          background: {
            default: "#121212",
            paper: "#1e1e1e",
          },
          text: {
            primary: "#e0e0e0",
            secondary: "#a0a0a0",
          },
        }),
  },
  typography: {
    fontFamily: '"Inter", sans-serif', // default body font
    h1: {
      fontFamily: '"Manrope", sans-serif',
      fontWeight: 600,
      fontSize: "3rem",
      "@media (max-width:600px)": { fontSize: "2rem" },
    },
    h2: {
      fontFamily: '"Manrope", sans-serif',
      fontWeight: 600,
      fontSize: "2.5rem",
      "@media (max-width:600px)": { fontSize: "1.8rem" },
    },
    h3: {
      fontFamily: '"Manrope", sans-serif',
      fontWeight: 500,
      fontSize: "2rem",
      "@media (max-width:600px)": { fontSize: "1.6rem" },
    },
    h4: {
      fontFamily: '"Manrope", sans-serif',
      fontWeight: 500,
      fontSize: "1.7rem",
      "@media (max-width:600px)": { fontSize: "1.4rem" },
    },
    h5: {
      fontFamily: '"Manrope", sans-serif',
      fontWeight: 500,
      fontSize: "1.4rem",
      "@media (max-width:600px)": { fontSize: "1.2rem" },
    },
    h6: {
      fontFamily: '"Manrope", sans-serif',
      fontWeight: 500,
      fontSize: "1.2rem",
      "@media (max-width:600px)": { fontSize: "1rem" },
    },
    body1: { fontFamily: '"Inter", sans-serif' },
    body2: { fontFamily: '"Inter", sans-serif' },
    button: {
      textTransform: "none" as const,
      fontWeight: 600,
      fontFamily: '"Inter", sans-serif',
    },
  },

  components: {
    MuiButton: {
      styleOverrides: {
        root: {
          borderRadius: 50,
          padding: "10px 24px",
          boxShadow: "0 4px 15px 0 rgba(0, 0, 0, 0.1)",
          transition: "all 0.3s ease-in-out",
        },
        containedPrimary: {
          background: "linear-gradient(45deg, #2575fc 30%, #2196f3 90%)",
          color: "white",
          "&:hover": {
            boxShadow: "0 6px 20px 0 rgba(33, 150, 243, 0.4)",
            transform: "translateY(-2px)",
          },
        },
        containedSecondary: {
          background: "linear-gradient(45deg, #6a11cb 30%, #2575fc 90%)",
          color: "white",
          "&:hover": {
            boxShadow: "0 6px 20px 0 rgba(106, 17, 203, 0.4)",
            transform: "translateY(-2px)",
          },
        },
      },
    },
    MuiAppBar: {
      styleOverrides: {
        root: {
          background: "linear-gradient(90deg, #6a11cb 0%, #2575fc 100%)",
          borderRadius: 0,
          outline: "solid 1px #2575fc",
        },
      },
    },
    MuiPaper: {
      styleOverrides: {
        root: {
          borderRadius: 16,
          backgroundImage: "none",
        },
      },
    },
    MuiCard: {
      styleOverrides: {
        root: {
          borderRadius: 16,
          boxShadow: "0 8px 32px 0 rgba(0, 0, 0, 0.1)",
        },
      },
    },
    MuiCssBaseline: {
      styleOverrides: {
        body: {
          backgroundColor: (theme: any) =>
            theme.palette.mode === "dark" ? "#121212" : "#f8f9fa",
          color: (theme: any) =>
            theme.palette.mode === "dark" ? "#e0e0e0" : "#343a40",
          minHeight: "100vh",
        },
      },
    },
  },
});

// theme factory
const theme = (mode: PaletteMode = "light") =>
  createTheme(getDesignTokens(mode));

export default theme;
