# Workspace task answer

The API app imports public exports from the domain package. It does not reach into internal source paths. Expose a root and supported subpaths through package.json exports, then link the packages through npm workspaces.
