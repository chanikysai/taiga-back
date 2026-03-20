export const settings = {
  // Other settings...
  gitOps: {
    enabled: false, // Default to disabled
    repoUrl: '',    // URL of the Git repository
    branch: 'main', // Branch to monitor
    policyPath: 'policies/', // Path within the repo where policy files are stored
    permifyApiUrl: '', // Permify API endpoint
    permifyApiKey: '', // API key for Permify
  },
};
