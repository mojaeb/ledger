const readEnv = (key, fallback = '') => {
  const value = import.meta.env[key]
  return value == null || value === '' ? fallback : value
}

export const env = {
  api: readEnv('VITE_API', 'http://127.0.0.1:9693/v1/'),
  version: readEnv('VITE_VERSION', '0.8.9'),
}

export default env
