import React, { useState } from "react";
import {
  Box,
  TextField,
  IconButton,
  Collapse,
  Paper,
  Typography,
  Button,
  Chip,
  Stack,
  useMediaQuery,
  useTheme,
} from "@mui/material";
import {
  Search as SearchIcon,
  FilterList as FilterIcon,
  ExpandLess as ExpandLessIcon,
  ExpandMore as ExpandMoreIcon,
} from "@mui/icons-material";
import SearchFilter from "./SearchFilters";
import type { SearchFilters, FilterOptions } from "./SearchFilters";

interface EnhancedSearchProps {
  searchTerm: string;
  setSearchTerm: (term: string) => void;
  filters: SearchFilters;
  setFilters: React.Dispatch<React.SetStateAction<SearchFilters>>;
  filterOptions?: FilterOptions;
  onSearch: () => void;
  onClear: () => void;
  isLoading?: boolean;
}

/**
 * EnhancedSearch component
 * - Provides a search input with optional filters
 * - Displays active filters as removable chips
 * - Responsive layout for mobile/tablet
 */
const EnhancedSearch: React.FC<EnhancedSearchProps> = ({
  searchTerm,
  setSearchTerm,
  filters,
  setFilters,
  filterOptions,
  onSearch,
  onClear,
  isLoading = false,
}) => {
  const [showFilters, setShowFilters] = useState(false);
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down("sm"));

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") onSearch();
  };

  const handleRemoveFilter = (key: string) => {
    setFilters((prev) => {
      const copy = { ...prev };
      delete copy[key];
      return copy;
    });
  };

  const activeFilters = Object.entries(filters).filter(
    ([k, v]) => k !== "q" && k !== "page" && v !== undefined && v !== null && v !== ""
  );

  return (
    <Paper sx={{ p: { xs: 1, sm: 2 }, mb: 3 }}>
      {/* Search input and action buttons */}
      <Box display="flex" gap={1} alignItems="center" mb={showFilters ? 2 : 0} flexDirection={{ xs: "column", sm: "row" }}>
        <TextField
          fullWidth
          label="Search by filename, tag, or content..."
          variant="outlined"
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          onKeyPress={handleKeyPress}
          sx={{ flexGrow: 1 }}
          size={isMobile ? "small" : "medium"}
        />

        <Box display="flex" gap={1} mt={{ xs: 1, sm: 0 }} width={{ xs: "100%", sm: "auto" }}>
          <IconButton
            onClick={onSearch}
            disabled={isLoading}
            sx={{
              background: "linear-gradient(45deg, #2196F3 30%, #21CBF3 90%)",
              color: "white",
              "&:hover": { background: "linear-gradient(45deg, #1976d2 30%, #1e88e5 90%)" },
              height: { xs: "48px", sm: "56px" },
              width: { xs: "48px", sm: "56px" },
              minWidth: "auto",
            }}
          >
            <SearchIcon fontSize={isMobile ? "small" : "medium"} />
          </IconButton>

          <Button
            variant="outlined"
            startIcon={<FilterIcon />}
            endIcon={showFilters ? <ExpandLessIcon /> : <ExpandMoreIcon />}
            onClick={() => setShowFilters((s) => !s)}
            sx={{ height: { xs: "48px", sm: "56px" }, minWidth: { xs: "100px", sm: "120px" }, fontSize: { xs: "0.75rem", sm: "0.875rem" } }}
            size={isMobile ? "small" : "medium"}
          >
            Filters
          </Button>

          <Button
            onClick={onClear}
            variant="outlined"
            sx={{ height: { xs: "48px", sm: "56px" }, fontSize: { xs: "0.75rem", sm: "0.875rem" } }}
            size={isMobile ? "small" : "medium"}
          >
            Clear
          </Button>
        </Box>
      </Box>

      {/* Collapsible filter section */}
      <Collapse in={showFilters}>
        <SearchFilter filters={filters} setFilters={setFilters} options={filterOptions} />
      </Collapse>

      {/* Active filters display */}
      {activeFilters.length > 0 && (
        <Box mt={2}>
          <Typography variant="body2" color="text.secondary" gutterBottom>
            Active filters:
          </Typography>
          <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
            {activeFilters.map(([key, value]) => {
              let label = "";
              switch (key) {
                case "mime_type": label = `Type: ${value}`; break;
                case "uploader": label = `Uploader: ${value}`; break;
                case "start_date": label = `From: ${value}`; break;
                case "end_date": label = `To: ${value}`; break;
                default: label = `${key}: ${Array.isArray(value) ? value.join(", ") : value}`;
              }
              return <Chip key={key} label={label} size="small" onDelete={() => handleRemoveFilter(key)} sx={{ mt: 0.5 }} />;
            })}
          </Stack>
        </Box>
      )}
    </Paper>
  );
};

export default EnhancedSearch;
