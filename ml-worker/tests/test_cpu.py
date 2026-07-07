import io

from app.core.cpu import detect_cpu_quota


class _FakeFile(io.StringIO):
    """Tracks close() calls so tests can assert every opened fd is closed."""

    def __init__(self, content, closed_paths, path):
        super().__init__(content)
        self._closed_paths = closed_paths
        self._path = path

    def close(self):
        self._closed_paths.append(self._path)
        super().close()


def test_detect_cpu_quota_cgroup_v1_closes_period_file(monkeypatch):
    closed_paths = []

    def fake_open(path, *args, **kwargs):
        if path == "/sys/fs/cgroup/cpu.max":
            raise FileNotFoundError(path)
        if path == "/sys/fs/cgroup/cpu/cpu.cfs_quota_us":
            return _FakeFile("100000", closed_paths, path)
        if path == "/sys/fs/cgroup/cpu/cpu.cfs_period_us":
            return _FakeFile("100000", closed_paths, path)
        raise FileNotFoundError(path)

    monkeypatch.setattr("builtins.open", fake_open)

    assert detect_cpu_quota() == 1
    assert "/sys/fs/cgroup/cpu/cpu.cfs_period_us" in closed_paths


def test_detect_cpu_quota_cgroup_v2_uses_cpu_max(monkeypatch):
    def fake_open(path, *args, **kwargs):
        if path == "/sys/fs/cgroup/cpu.max":
            return io.StringIO("200000 100000")
        raise FileNotFoundError(path)

    monkeypatch.setattr("builtins.open", fake_open)

    assert detect_cpu_quota() == 2


def test_detect_cpu_quota_falls_back_when_no_cgroup_files(monkeypatch):
    def fake_open(path, *args, **kwargs):
        raise FileNotFoundError(path)

    monkeypatch.setattr("builtins.open", fake_open)

    result = detect_cpu_quota()
    assert result >= 1
