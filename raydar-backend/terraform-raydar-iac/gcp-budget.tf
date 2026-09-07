# --- Budget alert: trial credits have no hard spending cap ---
resource "google_monitoring_notification_channel" "budget_email" {
  display_name = "${local.service_name} budget alert"
  type         = "email"
  labels = {
    email_address = var.budget_alert_email
  }

  depends_on = [google_project_service.apis]
}

resource "google_billing_budget" "budget" {
  billing_account = var.gcp_billing_account_id
  display_name    = "${local.service_name} budget"

  budget_filter {
    projects = ["projects/${var.gcp_project_id}"]
    # Alert on gross spend -- the default nets out trial credits, hiding spend for the whole credit period.
    credit_types_treatment = "EXCLUDE_ALL_CREDITS"
  }

  amount {
    specified_amount {
      currency_code = "USD"
      units         = "60"
    }
  }

  threshold_rules {
    threshold_percent = 0.5
  }

  threshold_rules {
    threshold_percent = 1.0
  }

  all_updates_rule {
    monitoring_notification_channels = [google_monitoring_notification_channel.budget_email.id]
    disable_default_iam_recipients   = false
  }
}
