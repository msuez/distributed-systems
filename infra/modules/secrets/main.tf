resource "aws_secretsmanager_secret" "this" {
  for_each = var.names

  name       = each.key
  kms_key_id = var.kms_key_arn
}

# Write-only: values never reach the plan or the state.
resource "aws_secretsmanager_secret_version" "this" {
  for_each = var.names

  secret_id                = aws_secretsmanager_secret.this[each.key].id
  secret_string_wo         = jsonencode(var.secret_values[each.key])
  secret_string_wo_version = var.revision
}
