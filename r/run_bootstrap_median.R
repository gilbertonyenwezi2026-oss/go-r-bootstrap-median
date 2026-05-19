bootstrap_median_se <- function(x, B = 1000) {
  n <- length(x)
  medians <- numeric(B)

  for (b in 1:B) {
    boot_sample <- sample(x, size = n, replace = TRUE)
    medians[b] <- median(boot_sample)
  }

  sd(medians)
}

run_case <- function(file_path, distribution_name, B = 1000) {
  data <- read.csv(file_path)
  x <- data$value

  start_time <- proc.time()
  se_median <- bootstrap_median_se(x, B)
  elapsed <- proc.time() - start_time

  data.frame(
    distribution = distribution_name,
    n = length(x),
    bootstrap_samples = B,
    se_median = se_median,
    runtime_seconds = elapsed[["elapsed"]]
  )
}

B <- 1000

results <- rbind(
  run_case("data/normal_data.csv", "Normal", B),
  run_case("data/positive_skew_data.csv", "Positive Skew", B),
  run_case("data/negative_skew_data.csv", "Negative Skew", B)
)

write.csv(results, "r/r_results.csv", row.names = FALSE)

print(results)