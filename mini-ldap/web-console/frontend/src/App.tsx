import React, { useState, useEffect } from "react";
import axios from "axios";
import { User, Lock, Search, Plus, Trash2, Edit2, LogOut, Loader2, Save, X } from "lucide-react";
import { cn } from "./lib/utils";

const API_BASE = "http://localhost:8080/api";

function App() {
  const [auth, setAuth] = useState(() => {
    const saved = localStorage.getItem("ldap_auth");
    return saved ? JSON.parse(saved) : null;
  });
  
  const [view, setView] = useState(() => {
    return localStorage.getItem("ldap_auth") ? "dashboard" : "login";
  });

  const handleLogin = (dn, password) => {
    const newAuth = { dn, password };
    setAuth(newAuth);
    localStorage.setItem("ldap_auth", JSON.stringify(newAuth));
    setView("dashboard");
  };

  const handleLogout = () => {
    setAuth(null);
    localStorage.removeItem("ldap_auth");
    setView("login");
  };

  if (view === "login") {
    return <Login onLogin={handleLogin} />;
  }

  return <Dashboard auth={auth} onLogout={handleLogout} />;
}

// -- Login Component --
function Login({ onLogin }) {
  const [dn, setDn] = useState("cn=admin,dc=example,dc=com");
  const [password, setPassword] = useState("adminpass");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError("");
    try {
      await axios.post(API_BASE + "/login", { dn, password });
      onLogin(dn, password);
    } catch (err) {
      setError(err.response?.data?.message || "Login failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex items-center justify-center min-h-screen bg-gray-100">
      <div className="w-full max-w-md p-8 bg-white rounded-lg shadow-md">
        <h1 className="mb-6 text-2xl font-bold text-center text-gray-800">Mini LDAP Console</h1>
        {error && <div className="p-3 mb-4 text-sm text-red-700 bg-red-100 rounded">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700">DN</label>
            <div className="relative mt-1">
              <User className="absolute left-3 top-2.5 h-5 w-5 text-gray-400" />
              <input
                type="text"
                value={dn}
                onChange={(e) => setDn(e.target.value)}
                className="w-full pl-10 pr-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="cn=admin,dc=example,dc=com"
                required
              />
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700">Password</label>
            <div className="relative mt-1">
              <Lock className="absolute left-3 top-2.5 h-5 w-5 text-gray-400" />
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="w-full pl-10 pr-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="********"
                required
              />
            </div>
          </div>
          <button
            type="submit"
            disabled={loading}
            className="w-full py-2 text-white bg-blue-600 rounded-md hover:bg-blue-700 disabled:opacity-50"
          >
            {loading ? <Loader2 className="w-5 h-5 mx-auto animate-spin" /> : "Sign In"}
          </button>
        </form>
      </div>
    </div>
  );
}

// -- Dashboard Component --
function Dashboard({ auth, onLogout }) {
  const [entries, setEntries] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [showAddModal, setShowAddModal] = useState(false);
  const [editingEntry, setEditingEntry] = useState(null);

  const fetchEntries = async () => {
    setLoading(true);
    try {
      const res = await axios.get(API_BASE + "/search", {
        headers: { "X-Ldap-Dn": auth.dn, "X-Ldap-Password": auth.password },
        params: { base: "ou=people,dc=example,dc=com", filter: "(objectClass=inetOrgPerson)" },
      });
      setEntries(res.data.entries || []);
    } catch (err) {
      setError("Failed to fetch entries: " + (err.response?.data?.message || err.message));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchEntries();
  }, []);

  const handleDelete = async (dn) => {
    if (!confirm(`Are you sure you want to delete ${dn}?`)) return;
    try {
      await axios.delete(API_BASE + "/delete", {
        headers: { "X-Ldap-Dn": auth.dn, "X-Ldap-Password": auth.password },
        params: { dn },
      });
      fetchEntries();
    } catch (err) {
      alert("Delete failed: " + (err.response?.data?.message || err.message));
    }
  };

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex justify-between items-center">
          <h1 className="text-xl font-bold text-gray-900 flex items-center gap-2">
            <div className="w-8 h-8 bg-blue-600 rounded flex items-center justify-center text-white text-sm">LD</div>
            Mini LDAP Console
          </h1>
          <div className="flex items-center gap-4">
            <span className="text-sm text-gray-500">{auth.dn}</span>
            <button onClick={onLogout} className="p-2 text-gray-500 hover:text-red-600">
              <LogOut className="w-5 h-5" />
            </button>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="flex justify-between items-center mb-6">
          <h2 className="text-lg font-semibold text-gray-700">People (ou=people)</h2>
          <button
            onClick={() => setShowAddModal(true)}
            className="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
          >
            <Plus className="w-4 h-4" /> Add User
          </button>
        </div>

        {error && <div className="p-4 mb-6 text-red-700 bg-red-100 rounded">{error}</div>}

        {loading ? (
          <div className="flex justify-center py-12">
            <Loader2 className="w-8 h-8 text-blue-600 animate-spin" />
          </div>
        ) : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {entries.map((entry) => (
              <UserCard
                key={entry.dn}
                entry={entry}
                onEdit={() => setEditingEntry(entry)}
                onDelete={() => handleDelete(entry.dn)}
              />
            ))}
          </div>
        )}
      </main>

      {showAddModal && (
        <EntryModal
          auth={auth}
          onClose={() => setShowAddModal(false)}
          onSuccess={() => {
            setShowAddModal(false);
            fetchEntries();
          }}
        />
      )}

      {editingEntry && (
        <EntryModal
          auth={auth}
          entry={editingEntry}
          onClose={() => setEditingEntry(null)}
          onSuccess={() => {
            setEditingEntry(null);
            fetchEntries();
          }}
        />
      )}
    </div>
  );
}

function UserCard({ entry, onEdit, onDelete }) {
  const getAttr = (name) => {
      // Handle case-insensitivity by finding key ignoring case
      const key = Object.keys(entry.attributes).find(k => k.toLowerCase() === name.toLowerCase());
      return key ? entry.attributes[key]?.[0] : "";
  };
  
  const uid = getAttr("uid");
  const cn = getAttr("cn");
  const mail = getAttr("mail");

  return (
    <div className="p-5 bg-white rounded-lg shadow hover:shadow-md transition-shadow border border-gray-100">
      <div className="flex justify-between items-start mb-3">
        <div className="w-10 h-10 bg-blue-100 rounded-full flex items-center justify-center text-blue-600 font-bold text-lg">
          {uid?.[0]?.toUpperCase() || "?"}
        </div>
        <div className="flex gap-1">
          <button onClick={onEdit} className="p-1.5 text-gray-400 hover:text-blue-600 rounded hover:bg-blue-50">
            <Edit2 className="w-4 h-4" />
          </button>
          <button onClick={onDelete} className="p-1.5 text-gray-400 hover:text-red-600 rounded hover:bg-red-50">
            <Trash2 className="w-4 h-4" />
          </button>
        </div>
      </div>
      <h3 className="font-semibold text-gray-900 text-lg">{cn || uid}</h3>
      <p className="text-sm text-gray-500 mb-1">{mail}</p>
      <p className="text-xs text-gray-400 font-mono truncate" title={entry.dn}>
        {entry.dn}
      </p>
    </div>
  );
}

function EntryModal({ auth, entry, onClose, onSuccess }) {
  const isEdit = !!entry;
  const [formData, setFormData] = useState({
    uid: "",
    cn: "",
    sn: "",
    mail: "",
    userPassword: "",
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (isEdit && entry) {
        const getAttr = (name) => {
            const key = Object.keys(entry.attributes).find(k => k.toLowerCase() === name.toLowerCase());
            return key ? entry.attributes[key]?.[0] || "" : "";
        };
      setFormData({
        uid: getAttr("uid"),
        cn: getAttr("cn"),
        sn: getAttr("sn"),
        mail: getAttr("mail"),
        userPassword: "", // Don't show password
      });
    }
  }, [isEdit, entry]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError("");

    try {
      if (isEdit) {
        // Modify
        const changes = [];
        // Helper to check diff
        const getAttr = (name) => {
            const key = Object.keys(entry.attributes).find(k => k.toLowerCase() === name.toLowerCase());
            return key ? entry.attributes[key]?.[0] || "" : "";
        };

        if (formData.mail !== getAttr("mail")) {
          changes.push({ operation: "replace", attribute: "mail", values: [formData.mail] });
        }
        if (formData.cn !== getAttr("cn")) {
            changes.push({ operation: "replace", attribute: "cn", values: [formData.cn] });
        }
        if (formData.sn !== getAttr("sn")) {
            changes.push({ operation: "replace", attribute: "sn", values: [formData.sn] });
        }
        // Simple implementation: only modify mail/cn/sn for now as per demo needs
        // Password change could be added here

        if (changes.length > 0) {
            await axios.post(
                API_BASE + "/modify",
                { dn: entry.dn, changes },
                { headers: { "X-Ldap-Dn": auth.dn, "X-Ldap-Password": auth.password } }
            );
        }
      } else {
        // Add
        const dn = `uid=${formData.uid},ou=people,dc=example,dc=com`;
        const attributes = {
          objectClass: ["inetOrgPerson", "organizationalPerson", "person", "top"],
          uid: [formData.uid],
          cn: [formData.cn],
          sn: [formData.sn || formData.uid], // Fallback
          mail: [formData.mail],
          userPassword: [formData.userPassword || "123456"], // Default pass
        };
        await axios.post(
          API_BASE + "/add",
          { dn, attributes },
          { headers: { "X-Ldap-Dn": auth.dn, "X-Ldap-Password": auth.password } }
        );
      }
      onSuccess();
    } catch (err) {
      setError("Operation failed: " + (err.response?.data?.message || err.message));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm">
      <div className="w-full max-w-md bg-white rounded-lg shadow-xl p-6">
        <div className="flex justify-between items-center mb-4">
          <h3 className="text-lg font-bold text-gray-900">{isEdit ? "Edit User" : "New User"}</h3>
          <button onClick={onClose} className="text-gray-400 hover:text-gray-600">
            <X className="w-5 h-5" />
          </button>
        </div>

        {error && <div className="p-3 mb-4 text-sm text-red-700 bg-red-100 rounded">{error}</div>}

        <form onSubmit={handleSubmit} className="space-y-4">
          {!isEdit && (
            <div>
              <label className="block text-sm font-medium text-gray-700">UID (Username)</label>
              <input
                type="text"
                value={formData.uid}
                onChange={(e) => setFormData({ ...formData, uid: e.target.value })}
                className="w-full mt-1 px-3 py-2 border rounded-md focus:ring-blue-500 focus:border-blue-500"
                required
              />
            </div>
          )}
          <div className="grid grid-cols-2 gap-4">
            <div>
                <label className="block text-sm font-medium text-gray-700">First Name (CN)</label>
                <input
                    type="text"
                    value={formData.cn}
                    onChange={(e) => setFormData({ ...formData, cn: e.target.value })}
                    className="w-full mt-1 px-3 py-2 border rounded-md focus:ring-blue-500 focus:border-blue-500"
                    required
                />
            </div>
            <div>
                <label className="block text-sm font-medium text-gray-700">Last Name (SN)</label>
                <input
                    type="text"
                    value={formData.sn}
                    onChange={(e) => setFormData({ ...formData, sn: e.target.value })}
                    className="w-full mt-1 px-3 py-2 border rounded-md focus:ring-blue-500 focus:border-blue-500"
                    required
                />
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700">Email</label>
            <input
              type="email"
              value={formData.mail}
              onChange={(e) => setFormData({ ...formData, mail: e.target.value })}
              className="w-full mt-1 px-3 py-2 border rounded-md focus:ring-blue-500 focus:border-blue-500"
              required
            />
          </div>
          {!isEdit && (
            <div>
              <label className="block text-sm font-medium text-gray-700">Password</label>
              <input
                type="password"
                value={formData.userPassword}
                onChange={(e) => setFormData({ ...formData, userPassword: e.target.value })}
                className="w-full mt-1 px-3 py-2 border rounded-md focus:ring-blue-500 focus:border-blue-500"
                placeholder="Default: 123456"
              />
            </div>
          )}

          <div className="flex justify-end gap-3 mt-6">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading}
              className="flex items-center gap-2 px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 disabled:opacity-50"
            >
              {loading && <Loader2 className="w-4 h-4 animate-spin" />}
              {isEdit ? "Save Changes" : "Create User"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

export default App;