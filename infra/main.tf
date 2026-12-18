variable "account" { type = string }
variable "region" { default = "eu-central-1" }
variable "subnets" { type = list(string) }
variable "security_group" { type = string }
variable "database_secret_arn" { type = string }
variable "alarm_topic_arn" { type = string }
variable "price_json" { default = "" }
variable "catalog_pricing" { default = false }
variable "enabled" { default = false }
provider "aws" {
  region              = var.region
  allowed_account_ids = [var.account]
}
locals { name = "cloudtrim-scan" }
resource "aws_cloudwatch_log_group" "scan" {
  name              = "/aws/lambda/${local.name}"
  retention_in_days = 30
}
resource "aws_iam_role" "scan" {
  name               = local.name
  assume_role_policy = jsonencode({ Version = "2012-10-17", Statement = [{ Effect = "Allow", Principal = { Service = "lambda.amazonaws.com" }, Action = "sts:AssumeRole" }] })
}
resource "aws_iam_role_policy" "scan" {
  role = aws_iam_role.scan.id
  policy = jsonencode({ Version = "2012-10-17", Statement = [
    { Effect = "Allow", Action = "ec2:DescribeVolumes", Resource = "*", Condition = { StringEquals = { "aws:RequestedRegion" = var.region } } },
    { Effect = "Allow", Action = "secretsmanager:GetSecretValue", Resource = var.database_secret_arn },
    { Effect = "Allow", Action = ["logs:CreateLogStream", "logs:PutLogEvents"], Resource = "${aws_cloudwatch_log_group.scan.arn}:*" },
    { Effect = "Allow", Action = ["ec2:CreateNetworkInterface", "ec2:DescribeNetworkInterfaces", "ec2:DescribeSubnets", "ec2:DeleteNetworkInterface", "ec2:AssignPrivateIpAddresses", "ec2:UnassignPrivateIpAddresses"], Resource = "*" },
    { Effect = "Deny", Action = ["ec2:CreateNetworkInterface", "ec2:DeleteNetworkInterface", "ec2:AssignPrivateIpAddresses", "ec2:UnassignPrivateIpAddresses"], Resource = "*", Condition = { ArnEquals = { "lambda:SourceFunctionArn" = "arn:aws:lambda:${var.region}:${var.account}:function:${local.name}" } } }
  ] })
}
resource "aws_lambda_function" "scan" {
  function_name                  = local.name
  role                           = aws_iam_role.scan.arn
  depends_on                     = [aws_iam_role_policy.scan]
  runtime                        = "provided.al2023"
  architectures                  = ["arm64"]
  handler                        = "bootstrap"
  filename                       = "scanner.zip"
  source_code_hash               = filebase64sha256("scanner.zip")
  memory_size                    = 512
  timeout                        = 165
  reserved_concurrent_executions = 1
  vpc_config {
    subnet_ids         = var.subnets
    security_group_ids = [var.security_group]
  }
  environment {
    variables = { SCAN_ACCOUNT = var.account, SCAN_REGIONS = var.region, DATABASE_SECRET_ARN = var.database_secret_arn, SCAN_PRICE = var.price_json, AWS_PRICE_LOOKUP = tostring(var.catalog_pricing) }
  }
}
resource "aws_cloudwatch_event_rule" "daily" {
  name                = local.name
  schedule_expression = "rate(1 day)"
  state               = var.enabled ? "ENABLED" : "DISABLED"
}
resource "aws_lambda_permission" "daily" {
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.scan.function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.daily.arn
}
resource "aws_cloudwatch_event_target" "daily" {
  rule       = aws_cloudwatch_event_rule.daily.name
  arn        = aws_lambda_function.scan.arn
  depends_on = [aws_lambda_permission.daily]
}
resource "aws_cloudwatch_log_metric_filter" "scan" {
  for_each       = toset(["duration_ms", "missed_regions", "unknown_prices"])
  name           = "cloudtrim-${each.key}"
  log_group_name = aws_cloudwatch_log_group.scan.name
  pattern        = "{ $.msg = \"scan\" && $.${each.key} = * }"
  metric_transformation {
    name      = each.key
    namespace = "CloudTrim"
    value     = "$.${each.key}"
  }
}
resource "aws_cloudwatch_metric_alarm" "unhealthy" {
  for_each            = toset(["Errors", "Throttles", "missed_regions", "unknown_prices"])
  alarm_name          = "cloudtrim-${each.key}"
  namespace           = contains(["Errors", "Throttles"], each.key) ? "AWS/Lambda" : "CloudTrim"
  dimensions          = contains(["Errors", "Throttles"], each.key) ? { FunctionName = local.name } : {}
  metric_name         = each.key
  statistic           = "Sum"
  period              = 300
  evaluation_periods  = 1
  comparison_operator = "GreaterThanThreshold"
  threshold           = 0
  treat_missing_data  = "notBreaching"
  alarm_actions       = [var.alarm_topic_arn]
}

resource "aws_cloudwatch_metric_alarm" "silence" {
  count               = var.enabled ? 1 : 0
  alarm_name          = "cloudtrim-no-invocation"
  namespace           = "AWS/Lambda"
  dimensions          = { FunctionName = local.name }
  metric_name         = "Invocations"
  statistic           = "Sum"
  period              = 3600
  evaluation_periods  = 26
  datapoints_to_alarm = 26
  comparison_operator = "LessThanThreshold"
  threshold           = 1
  treat_missing_data  = "breaching"
  alarm_actions       = [var.alarm_topic_arn]
}
resource "aws_iam_role_policy" "catalog" {
  count  = var.catalog_pricing ? 1 : 0
  role   = aws_iam_role.scan.id
  policy = jsonencode({ Version = "2012-10-17", Statement = [{ Effect = "Allow", Action = "pricing:GetProducts", Resource = "*" }] })
}
