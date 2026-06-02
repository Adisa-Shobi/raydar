import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/template_submission.dart';

void main() {
  group('SubmissionStatus.fromApi', () {
    test('maps known values', () {
      expect(
        SubmissionStatus.fromApi('awaiting_forward'),
        SubmissionStatus.awaitingForward,
      );
      expect(
        SubmissionStatus.fromApi('redacted_preview'),
        SubmissionStatus.redactedPreview,
      );
      expect(SubmissionStatus.fromApi('pending'), SubmissionStatus.pending);
      expect(SubmissionStatus.fromApi('approved'), SubmissionStatus.approved);
      expect(SubmissionStatus.fromApi('rejected'), SubmissionStatus.rejected);
    });

    test('maps unknown/future values to unknown without throwing', () {
      expect(
        SubmissionStatus.fromApi('some_new_status'),
        SubmissionStatus.unknown,
      );
      expect(SubmissionStatus.fromApi(''), SubmissionStatus.unknown);
    });
  });

  group('TemplateSubmission.fromJson', () {
    test('parses a full submission with a redacted email', () {
      final json = {
        'id': 'sub-1',
        'bank_name': 'Zenith Bank',
        'country': 'NG',
        'status': 'redacted_preview',
        'submission_token': 'RDR-AAAA-BBBB-CCCC',
        'token_expires_at': '2025-06-03T10:30:00Z',
        'submitted_at': '2025-06-02T10:30:00Z',
        'reviewed_at': null,
        'sample_emails': [
          {
            'id': 'email-1',
            'subject': 'Account Alert',
            'body':
                'Dear [REDACTED], your account [REDACTED] received NGN 1,200',
            'sender_email': '[REDACTED]@zenithbank.com',
            'received_at': '2025-06-02T09:15:00Z',
            'redaction_metadata': {
              'counts': {'email': 1, 'account_number': 1},
            },
          },
        ],
      };

      final sub = TemplateSubmission.fromJson(json);

      expect(sub.id, 'sub-1');
      expect(sub.bankName, 'Zenith Bank');
      expect(sub.country, 'NG');
      expect(sub.status, SubmissionStatus.redactedPreview);
      expect(sub.rawStatus, 'redacted_preview');
      expect(sub.token, 'RDR-AAAA-BBBB-CCCC');
      expect(sub.reviewedAt, isNull);
      expect(sub.sampleEmails, hasLength(1));

      final email = sub.latestEmail!;
      expect(email.subject, 'Account Alert');
      expect(email.senderEmail, '[REDACTED]@zenithbank.com');
      expect(email.redactionMetadata.counts['email'], 1);
      expect(email.redactionMetadata.totalRedactions, 2);
    });

    test('parses a submission with no sample emails', () {
      final json = {
        'id': 'sub-2',
        'bank_name': 'Access Bank',
        'country': 'NG',
        'status': 'awaiting_forward',
        'submission_token': 'RDR-1111-2222-3333',
        'token_expires_at': '2025-06-03T10:30:00Z',
        'submitted_at': '2025-06-02T10:30:00Z',
        'sample_emails': [],
      };

      final sub = TemplateSubmission.fromJson(json);

      expect(sub.status, SubmissionStatus.awaitingForward);
      expect(sub.sampleEmails, isEmpty);
      expect(sub.latestEmail, isNull);
    });

    test('keeps an unknown status string in rawStatus', () {
      final json = {
        'id': 'sub-3',
        'bank_name': 'Some Bank',
        'country': 'KE',
        'status': 'archived',
        'submission_token': 'RDR-9999-8888-7777',
        'token_expires_at': '2025-06-03T10:30:00Z',
        'submitted_at': '2025-06-02T10:30:00Z',
      };

      final sub = TemplateSubmission.fromJson(json);

      expect(sub.status, SubmissionStatus.unknown);
      expect(sub.rawStatus, 'archived');
      expect(sub.sampleEmails, isEmpty);
    });

    test('isTokenExpired reflects token_expires_at', () {
      final expired = TemplateSubmission.fromJson({
        'id': 'sub-4',
        'bank_name': 'B',
        'country': 'NG',
        'status': 'awaiting_forward',
        'submission_token': 'RDR-0000-0000-0000',
        'token_expires_at': '2000-01-01T00:00:00Z',
        'submitted_at': '2000-01-01T00:00:00Z',
      });
      expect(expired.isTokenExpired, isTrue);
    });
  });
}
