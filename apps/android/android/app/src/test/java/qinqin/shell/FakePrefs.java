package qinqin.shell;

import android.content.Context;
import android.content.ContextWrapper;
import android.content.SharedPreferences;
import java.util.HashMap;
import java.util.Map;
import java.util.Set;

/** In-memory SharedPreferences and a Context that hands them out, for the shell's stores in plain JUnit. */
final class FakePrefs implements SharedPreferences {
    final Map<String, Object> values = new HashMap<>();

    static Context context(FakePrefs prefs) {
        return new ContextWrapper(null) {
            @Override
            public SharedPreferences getSharedPreferences(String name, int mode) {
                return prefs;
            }
        };
    }

    @Override public Map<String, ?> getAll() { return new HashMap<>(values); }
    @Override public String getString(String k, String d) { return values.containsKey(k) ? (String) values.get(k) : d; }
    @SuppressWarnings("unchecked")
    @Override public Set<String> getStringSet(String k, Set<String> d) { return values.containsKey(k) ? (Set<String>) values.get(k) : d; }
    @Override public int getInt(String k, int d) { return values.containsKey(k) ? (Integer) values.get(k) : d; }
    @Override public long getLong(String k, long d) { return values.containsKey(k) ? (Long) values.get(k) : d; }
    @Override public float getFloat(String k, float d) { return values.containsKey(k) ? (Float) values.get(k) : d; }
    @Override public boolean getBoolean(String k, boolean d) { return values.containsKey(k) ? (Boolean) values.get(k) : d; }
    @Override public boolean contains(String k) { return values.containsKey(k); }
    @Override public void registerOnSharedPreferenceChangeListener(OnSharedPreferenceChangeListener l) {}
    @Override public void unregisterOnSharedPreferenceChangeListener(OnSharedPreferenceChangeListener l) {}

    @Override
    public Editor edit() {
        Map<String, Object> put = new HashMap<>();
        Set<String> removed = new java.util.HashSet<>();
        boolean[] cleared = {false};
        return new Editor() {
            @Override public Editor putString(String k, String v) { put.put(k, v); return this; }
            @Override public Editor putStringSet(String k, Set<String> v) { put.put(k, v); return this; }
            @Override public Editor putInt(String k, int v) { put.put(k, v); return this; }
            @Override public Editor putLong(String k, long v) { put.put(k, v); return this; }
            @Override public Editor putFloat(String k, float v) { put.put(k, v); return this; }
            @Override public Editor putBoolean(String k, boolean v) { put.put(k, v); return this; }
            @Override public Editor remove(String k) { removed.add(k); return this; }
            @Override public Editor clear() { cleared[0] = true; return this; }
            @Override public boolean commit() { apply(); return true; }
            @Override public void apply() {
                if (cleared[0]) values.clear();
                for (String k : removed) values.remove(k);
                values.putAll(put);
            }
        };
    }
}
