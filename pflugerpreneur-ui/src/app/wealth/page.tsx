import Link from "next/link";

export default function WealthPage() {
  return (
    <div className="min-h-screen bg-gradient-to-b from-blue-50 to-white">
      <header className="flex items-center justify-between px-8 py-4 bg-white shadow-sm">
        <div className="flex items-center gap-4">
          <Link
            href="/"
            className="text-gray-700 font-medium hover:text-gray-900 transition-colors"
            title="Home"
          >
            Home
          </Link>
          <span className="h-6 w-px bg-gray-300"></span>
          <nav className="flex items-center gap-6">
            <Link
              href="/ideas"
              className="text-gray-700 font-medium hover:text-gray-900 transition-colors"
              title="no bad ideas"
            >
              Ideas
            </Link>
            <Link
              href="/wealth"
              className="text-gray-700 font-medium hover:text-gray-900 transition-colors"
              title="building generational wealth"
            >
              Wealth
            </Link>
          </nav>
        </div>
        <Link
          href="#"
          className="text-gray-700 hover:text-gray-900 transition-colors"
          title="profile"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
            strokeWidth={1.5}
            stroke="currentColor"
            className="w-6 h-6"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              d="M15.75 6a3.75 3.75 0 1 1-7.5 0 3.75 3.75 0 0 1 7.5 0ZM4.501 20.118a7.5 7.5 0 0 1 14.998 0A17.933 17.933 0 0 1 12 21.75c-2.676 0-5.216-.584-7.499-1.632Z"
            />
          </svg>
        </Link>
      </header>
      <main className="flex flex-col items-center justify-center py-32 px-4 text-center">
        <h1 className="text-5xl font-bold text-gray-900 mb-4">Wealth</h1>
        <p className="text-xl text-gray-600 max-w-xl">
          Building generational wealth for Pflugerville entrepreneurs.
        </p>
      </main>
    </div>
  );
}
