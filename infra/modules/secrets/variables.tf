variable "names" {
  description = "Names of the secrets to create."
  type        = set(string)
}

variable "secret_values" {
  description = "Key-value content of each secret, by secret name."
  type        = map(map(string))
  sensitive   = true
  ephemeral   = true
}

variable "revision" {
  description = "Increase it to write changed values."
  type        = number
  default     = 1
}

variable "kms_key_arn" {
  description = "Key that encrypts the secrets."
  type        = string
}
