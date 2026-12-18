// Configure these when building releases for your own repository.
export const GITHUB_REPO = import.meta.env.VITE_UPDATE_REPOSITORY?.trim() || ''
export const DOCKER_IMAGE = import.meta.env.VITE_DOCKER_IMAGE?.trim() || ''
