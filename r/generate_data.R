set.seed(431)

n <- 10000

normal_data <- rnorm(n, mean = 100, sd = 10)

positive_skew_data <- rlnorm(n, meanlog = log(100), sdlog = 0.25)

negative_skew_data <- 200 - rlnorm(n, meanlog = log(100), sdlog = 0.25)

write.csv(data.frame(value = normal_data), "data/normal_data.csv", row.names = FALSE)
write.csv(data.frame(value = positive_skew_data), "data/positive_skew_data.csv", row.names = FALSE)
write.csv(data.frame(value = negative_skew_data), "data/negative_skew_data.csv", row.names = FALSE)