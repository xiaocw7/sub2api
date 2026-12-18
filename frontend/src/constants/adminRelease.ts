// Release settings can be overridden when building a deployment.
export const GITHUB_REPO = import.meta.env.VITE_UPDATE_REPOSITORY?.trim() || 'xiaocw7/sub2api'
export const DOCKER_IMAGE = import.meta.env.VITE_DOCKER_IMAGE?.trim() || ''
