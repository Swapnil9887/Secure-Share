import React from "react";
import {
  Box,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  TextField,
  Typography,
  Button,
  useMediaQuery,
  useTheme,
} from "@mui/material";
import { Clear as ClearIcon } from "@mui/icons-material";

// --- TYPE DEFINITIONS ---
export type FilterOptions = {
  mime_types?: string[] | null;
  uploaders?: string[] | null;
};

export type SearchFilters = {
  [key: string]: any;
  q?: string;
  page?: number;
  mime_type?: string;
  uploader?: string;
  start_date?: string;
  end_date?: string;
  min_size?: number;
  max_size?: number;
  tags?: string[];
};

interface Props {
  filters: SearchFilters;
  setFilters: React.Dispatch<React.SetStateAction<SearchFilters>>;
  options?: FilterOptions;
}
// --- END OF TYPE DEFINITIONS ---

/**
 * SearchFilter Component
 * - Displays advanced search filters for files
 * - Includes MIME type, uploader, date range, and size range
 * - Clear button resets all filters except search query
 * - Fully responsive for mobile/tablet
 */
const SearchFilter: React.FC<Props> = ({ filters, setFilters, options }) => {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));

  // --- Handle changes to any filter field ---
  const handleFilterChange = (field: keyof SearchFilters, value: string | number | undefined) => {
    setFilters(prev => {
      const newFilters = { ...prev };

      // Remove filter if value is empty or undefined
      if (value === '' || value === undefined) {
        delete newFilters[field];
      } else {
        // Convert dates to ISO format
        if ((field === 'start_date' || field === 'end_date') && typeof value === 'string') {
          const localDate = new Date(value + 'T00:00:00');

          if (field === 'start_date') {
            newFilters[field] = localDate.toISOString();
          } else {
            const endOfDay = new Date(localDate.getTime() + (24 * 60 * 60 * 1000 - 1));
            newFilters[field] = endOfDay.toISOString();
          }
        } else {
          newFilters[field] = value;
        }
      }

      return newFilters;
    });
  };

  // --- Clear all filters except the search query ---
  const clearFilters = () => {
    setFilters((prev) => {
      const kept: SearchFilters = {};
      if (prev.q) kept.q = prev.q;
      kept.page = 1;
      return kept;
    });
  };

  return (
    <Box
      sx={{
        p: { xs: 1, sm: 2 },
        border: "1px solid",
        borderColor: "divider",
        borderRadius: 2,
        bgcolor: "background.paper",
        mt: 1,
      }}
    >
      {/* Header: Title + Clear Button */}
      <Box
        display="flex"
        justifyContent="space-between"
        alignItems="center"
        mb={2}
        flexDirection={isMobile ? "column" : "row"}
        gap={isMobile ? 1 : 0}
      >
        <Typography variant="h6" fontSize={{ xs: '1rem', sm: '1.25rem' }}>Advanced Filters</Typography>
        <Button
          variant="text"
          size="small"
          color="error"
          startIcon={<ClearIcon />}
          onClick={clearFilters}
          sx={{ fontSize: { xs: '0.75rem', sm: '0.875rem' } }}
        >
          Clear Filters
        </Button>
      </Box>

      {/* --- Filter Fields --- */}
      <Box
        sx={{
          display: "flex",
          flexWrap: "wrap",
          gap: 2,
          alignItems: "center",
        }}
      >
        {/* MIME Type */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0, width: isMobile ? '100%' : 'auto' }}>
          <FormControl fullWidth variant="outlined" size={isMobile ? "small" : "medium"}>
            <InputLabel id="mime-type-label">MIME Type</InputLabel>
            <Select
              labelId="mime-type-label"
              label="MIME Type"
              value={filters.mime_type ?? ""}
              onChange={(e) => handleFilterChange("mime_type", e.target.value as string)}
            >
              <MenuItem value=""><em>All Types</em></MenuItem>
              {(options?.mime_types ?? []).map((type) => (
                <MenuItem key={type} value={type}>{type}</MenuItem>
              ))}
            </Select>
          </FormControl>
        </Box>

        {/* Uploader */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0, width: isMobile ? '100%' : 'auto' }}>
          <FormControl fullWidth variant="outlined" size={isMobile ? "small" : "medium"}>
            <InputLabel id="uploader-label">Uploader</InputLabel>
            <Select
              labelId="uploader-label"
              label="Uploader"
              value={filters.uploader ?? ""}
              onChange={(e) => handleFilterChange("uploader", e.target.value as string)}
            >
              <MenuItem value=""><em>All Uploaders</em></MenuItem>
              {(options?.uploaders ?? []).map((uploader) => (
                <MenuItem key={uploader} value={uploader}>{uploader}</MenuItem>
              ))}
            </Select>
          </FormControl>
        </Box>

        {/* Date Range */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0, width: isMobile ? '100%' : 'auto' }}>
          <TextField
            fullWidth
            label="From Date"
            type="date"
            InputLabelProps={{ shrink: true }}
            value={filters.start_date ? new Date(filters.start_date).toISOString().split('T')[0] : ""}
            onChange={(e) => handleFilterChange("start_date", e.target.value)}
            size={isMobile ? "small" : "medium"}
          />
        </Box>

        <Box sx={{ flex: "1 1 200px", minWidth: 0, width: isMobile ? '100%' : 'auto' }}>
          <TextField
            fullWidth
            label="To Date"
            type="date"
            InputLabelProps={{ shrink: true }}
            value={filters.end_date ? new Date(filters.end_date).toISOString().split('T')[0] : ""}
            onChange={(e) => handleFilterChange("end_date", e.target.value)}
            size={isMobile ? "small" : "medium"}
          />
        </Box>

        {/* Size Range */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0, width: isMobile ? '100%' : 'auto' }}>
          <TextField
            fullWidth
            label="Min Size (bytes)"
            type="number"
            value={filters.min_size ?? ""}
            onChange={(e) => handleFilterChange("min_size", e.target.value ? Number(e.target.value) : undefined)}
            size={isMobile ? "small" : "medium"}
          />
        </Box>

        <Box sx={{ flex: "1 1 200px", minWidth: 0, width: isMobile ? '100%' : 'auto' }}>
          <TextField
            fullWidth
            label="Max Size (bytes)"
            type="number"
            value={filters.max_size ?? ""}
            onChange={(e) => handleFilterChange("max_size", e.target.value ? Number(e.target.value) : undefined)}
            size={isMobile ? "small" : "medium"}
          />
        </Box>
      </Box>
    </Box>
  );
};

export default SearchFilter;
