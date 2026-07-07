import math
import os


def detect_cpu_quota() -> int:
    """Best-effort container CPU quota. PyTorch's default thread pool sizes off
    os.cpu_count(), which reports the *host's* core count in a shared/burstable
    container - oversubscribing threads past the actual cgroup quota causes
    context-switch thrashing that gets worse the longer inference runs. Falls
    back to sched_getaffinity, then os.cpu_count(), if no cgroup limit is set.
    """
    for path in ("/sys/fs/cgroup/cpu.max", "/sys/fs/cgroup/cpu/cpu.cfs_quota_us"):
        try:
            with open(path) as f:
                content = f.read().split()
            if path.endswith("cpu.max"):
                quota, period = content[0], int(content[1])
            else:
                with open(path.replace("cfs_quota_us", "cfs_period_us")) as pf:
                    period = int(pf.read())
                quota = content[0]
            if quota != "max" and int(quota) > 0:
                return max(1, math.ceil(int(quota) / period))
        except (FileNotFoundError, OSError, ValueError, IndexError):
            continue
    if hasattr(os, "sched_getaffinity"):
        return len(os.sched_getaffinity(0))
    return os.cpu_count() or 1
