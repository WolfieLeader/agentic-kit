variable "name" {
  description = "The bucket's name."
  type        = string
}

variable "admin_password" {
  description = "The password nobody prints."
  type        = string
  sensitive   = true
}
