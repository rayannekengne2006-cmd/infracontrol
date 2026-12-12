/** @type {import('next').NextConfig} */
const nextConfig = {
  allowedDevOrigins: ['10.144.13.25'],
  typescript: {
    ignoreBuildErrors: true,
  },
  images: {
    unoptimized: true,
  },
}

export default nextConfig
