terraform {
  required_version = "1.13.11"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.0.0"
    }
  }
}

resource "aws_s3_bucket" "this" {
  bucket = "Not_A_Valid_Bucket_Name"
}

resource "aws_s3_bucket" "named" {
  bucket = var.name
}
