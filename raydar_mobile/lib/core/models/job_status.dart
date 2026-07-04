class JobStatus {
  final String jobId;
  final String type;
  final String userId;
  final String status;
  final int progress;
  final String? error;
  final Map<String, dynamic> metadata;

  JobStatus({
    required this.jobId,
    required this.type,
    required this.userId,
    required this.status,
    required this.progress,
    this.error,
    this.metadata = const {},
  });

  factory JobStatus.fromJson(Map<String, dynamic> json) {
    return JobStatus(
      jobId: json['job_id'] as String,
      type: json['type'] as String,
      userId: json['user_id'] as String,
      status: json['status'] as String,
      progress: json['progress'] as int? ?? 0,
      error: json['error'] as String?,
      metadata: json['metadata'] as Map<String, dynamic>? ?? {},
    );
  }
}
