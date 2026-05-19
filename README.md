# Go vs. R Bootstrap Median Standard Error

## Project Overview

This project evaluates whether the Go programming language can replace or supplement R for a computer-intensive statistical workload. The selected method is **bootstrap estimation of the standard error of the median**, a simulation-based inference technique that is well supported in R and practical to implement directly in Go.

The management problem is based on a research consultancy that has used R for many years because of the Comprehensive R Archive Network (CRAN) and its large statistical package ecosystem. The consultancy is interested in Go because of its compiled performance, efficient memory management, and ability to use modern multi-core processors. The central question is whether Go can reduce runtime and cloud-computing costs enough to justify moving some statistical workloads away from R.

This project compares R and Go implementations using the same datasets, the same number of bootstrap samples, and the same statistical objective: estimating the standard error of the median for three distribution shapes.

---

## Management Problem

A research consultancy has used R as its primary statistical computing platform for many years. R is a strong choice for statistical research because CRAN provides many mature packages for applied statistics, simulation, machine learning, and data visualization. However, the consultancy is concerned about increasing cloud-computing costs when running computer-intensive methods on large datasets.

The firm wants to know:

1. How easy is it to use Go in place of R for a selected statistical method?
2. Can Go produce comparable statistical results?
3. Does Go reduce runtime and memory requirements?
4. What percentage of cloud-computing costs might be saved by moving selected workloads from R to Go?

This project answers those questions using bootstrap estimation of the standard error of the median.

---

## Selected Statistical Method

**Selected method:** Bootstrapping and simulation-based inference  
**Specific implementation:** Bootstrap estimation of the standard error of the median

Bootstrapping is a distribution-free resampling method. Instead of relying on a closed-form standard error formula, the method repeatedly samples from the observed data **with replacement**, calculates a statistic for each bootstrap sample, and then estimates uncertainty from the distribution of the bootstrap statistics.

For this project, the statistic of interest is the **median**. The median is useful because it is more robust to skewness and outliers than the mean. However, the standard error of the median is less straightforward than the standard error of the mean, especially when the underlying distribution is skewed. This makes bootstrap sampling a practical and appropriate method.

---

## Bootstrap Algorithm

The bootstrap median standard error algorithm follows these steps:

1. Read the original dataset of `n` observations.
2. Draw a bootstrap sample of size `n` from the original data, sampling with replacement.
3. Compute the median of the bootstrap sample.
4. Repeat steps 2 and 3 for `B` bootstrap samples.
5. Store all `B` bootstrap medians.
6. Compute the standard deviation of the bootstrap medians.
7. Use that standard deviation as the estimated standard error of the median.

In this project:

- Each dataset contains `10,000` observations.
- Each run uses `1,000` bootstrap samples.
- Three distributions are tested:
  - Normal distribution
  - Positively skewed distribution
  - Negatively skewed distribution

---

## R Packages Reviewed

The assignment requires identifying R packages from CRAN for the selected method. The following R resources were reviewed:

| Package / Resource | Purpose | URL |
|---|---|---|
| CRAN | Main repository for R packages | https://cran.r-project.org/ |
| `boot` | General bootstrap functions and datasets from Davison and Hinkley | https://cran.r-project.org/web/packages/boot/index.html |
| `bootstrap` | Functions from Efron and Tibshirani's bootstrap text | https://cran.r-project.org/web/packages/bootstrap/index.html |
| Base R `sample()` | Used for direct bootstrap sampling with replacement | https://www.r-project.org/ |

Although mature R packages exist for bootstrap methods, this project uses a direct base R implementation with `sample()` so that the R logic is transparent and easier to compare with the custom Go implementation.

---

## Go Packages and Tools Reviewed

The Go implementation was developed primarily with the Go standard library. The standard library was sufficient for CSV reading, sorting, random sampling, timing, memory measurement, logging, testing, benchmarking, and profiling.

| Go Resource | Purpose | URL |
|---|---|---|
| Go standard library | Core implementation, CSV, sorting, logging, testing | https://pkg.go.dev/std |
| `testing` package | Unit tests and benchmarks | https://pkg.go.dev/testing |
| `runtime` package | Memory statistics | https://pkg.go.dev/runtime |
| `pprof` | CPU and memory profiling | https://pkg.go.dev/runtime/pprof |
| Mersenne Twister for Go | Optional RNG package suggested by the assignment | https://github.com/seehuhn/mt19937 |

The final implementation used Go's standard random number generator for simplicity and reproducibility through a fixed seed. The Mersenne Twister package was reviewed because the assignment notes that R and Python use Mersenne Twister and suggests it for cross-language Monte Carlo comparisons.

---

## Repository Structure

```text
go-r-bootstrap-median/
│
├── README.md
├── go.mod
│
├── data/
│   ├── normal_data.csv
│   ├── positive_skew_data.csv
│   └── negative_skew_data.csv
│
├── r/
│   ├── generate_data.R
│   ├── run_bootstrap_median.R
│   └── r_results.csv
│
├── go/
│   ├── main.go
│   ├── bootstrap.go
│   ├── bootstrap_test.go
│   └── benchmark_test.go
│
├── results/
│   ├── go_results.csv
│   ├── performance_summary.csv
│   └── comparison_table.md
│
├── logs/
│   ├── go_run.log
│   └── genai_tools_log.txt
│
├── cpu.out
├── mem.out
└── bootstrap_median.exe
```

---

## Data Generation

The datasets were generated in R so that both R and Go could use the same input files. This is important because the assignment requires the R and Go implementations to be compared using the same input data.

Three datasets were created:

1. `normal_data.csv` — symmetric normal distribution
2. `positive_skew_data.csv` — positively skewed distribution
3. `negative_skew_data.csv` — negatively skewed distribution

Each dataset contains one numeric column named `value`.

Example R data-generation logic:

```r
set.seed(431)

n <- 10000

normal_data <- rnorm(n, mean = 100, sd = 10)
positive_skew_data <- rlnorm(n, meanlog = log(100), sdlog = 0.25)
negative_skew_data <- 200 - rlnorm(n, meanlog = log(100), sdlog = 0.25)

write.csv(data.frame(value = normal_data), "data/normal_data.csv", row.names = FALSE)
write.csv(data.frame(value = positive_skew_data), "data/positive_skew_data.csv", row.names = FALSE)
write.csv(data.frame(value = negative_skew_data), "data/negative_skew_data.csv", row.names = FALSE)
```

Run the data-generation script from the project root:

```bash
Rscript r/generate_data.R
```

---

## R Implementation

The R implementation estimates the bootstrap standard error of the median using base R. For each distribution, the script reads the CSV file, performs bootstrap resampling, calculates the median of each bootstrap sample, and then computes the standard deviation of the bootstrap medians.

Run the R script from the project root:

```bash
Rscript r/run_bootstrap_median.R
```

Latest R output:

```text
   distribution     n bootstrap_samples se_median runtime_seconds
1        Normal 10000              1000 0.1217086            0.83
2 Positive Skew 10000              1000 0.2951382            0.82
3 Negative Skew 10000              1000 0.3421930            0.81
```

The R implementation shows that bootstrap sampling is easy to implement in R. The syntax is concise, and R's built-in statistical functions make it a strong environment for research and method validation.

---

## Go Implementation

The Go implementation was developed as a custom program using idiomatic Go. The program reads the same CSV files generated by R, performs bootstrap sampling with replacement, computes bootstrap medians, estimates the standard error, records runtime, reports memory use, and writes results to a CSV file.

The Go implementation includes separate functions for:

- Reading CSV values
- Computing the median
- Computing standard deviation
- Running bootstrap median standard error estimation
- Writing results
- Logging runtime and memory statistics

This modular design makes the code easier to test, benchmark, and reuse.

Run the Go application from the project root:

```bash
go run ./go
```

Or build and run the Windows executable:

```bash
go build -o bootstrap_median.exe ./go
winpty ./bootstrap_median.exe
```

On this Windows/Git Bash environment, running the executable directly with `./bootstrap_median.exe` returned a permission error. Running it with `winpty` completed successfully.

Successful executable output:

```text
Go bootstrap median analysis completed successfully.
```

---

## Go Results

The Go program writes output to:

```text
results/go_results.csv
```

Latest Go output:

```text
distribution,n,bootstrap_samples,se_median,runtime_seconds,memory_mb
Normal,10000,1000,0.127321,0.715943,78.2391
Positive Skew,10000,1000,0.293111,0.651860,78.2164
Negative Skew,10000,1000,0.355764,0.649379,78.2161
```

The Go implementation produced bootstrap standard error estimates that were reasonably close to the R estimates. Because bootstrap sampling is random, exact equality is not expected unless the random-number generators and sampling streams are matched exactly. The important result is that the Go estimates are statistically comparable to the R estimates across all three distribution shapes.

---

## Testing

The Go project includes unit tests for critical functions. The tests verify that median calculation, standard deviation calculation, bootstrap standard error estimation, and seeded reproducibility work correctly.

Run unit tests:

```bash
go test ./go
```

Test output:

```text
ok      go-r-bootstrap-median/go        1.827s
```

Tests included:

| Test | Purpose |
|---|---|
| `TestMedianOddLength` | Confirms correct median for odd-length slices |
| `TestMedianEvenLength` | Confirms correct median for even-length slices |
| `TestStandardDeviationPositive` | Confirms standard deviation is positive for variable data |
| `TestBootstrapMedianSEReturnsPositiveValue` | Confirms bootstrap SE is positive |
| `TestBootstrapReproducibility` | Confirms repeated runs with the same seed produce the same result |

Testing was important because the Go implementation was built manually rather than relying on a mature statistical package like R's `boot` or `bootstrap`.

---

## Benchmarking

Go benchmarking was performed using:

```bash
go test ./go -bench=. -benchmem
```

Benchmark output:

```text
goos: windows
goarch: amd64
pkg: go-r-bootstrap-median/go
cpu: Intel(R) Core(TM) Ultra 7 256V
BenchmarkBootstrapMedianSE-8           2         655141500 ns/op        82061796 B/op       1008 allocs/op
PASS
ok      go-r-bootstrap-median/go        2.687s
```

Interpretation:

| Metric | Result | Interpretation |
|---|---:|---|
| Runtime | `655141500 ns/op` | Approximately 0.655 seconds per benchmark operation |
| Memory | `82061796 B/op` | Approximately 82.06 MB allocated per operation |
| Allocations | `1008 allocs/op` | Approximately 1,008 allocations per operation |

The benchmark confirmed that the Go implementation runs successfully and provides measurable runtime and memory-allocation statistics.

---

## Profiling

CPU and memory profiling were performed using:

```bash
go test ./go -bench=. -benchmem -cpuprofile cpu.out -memprofile mem.out
```

Profiling benchmark output:

```text
goos: windows
goarch: amd64
pkg: go-r-bootstrap-median/go
cpu: Intel(R) Core(TM) Ultra 7 256V
BenchmarkBootstrapMedianSE-8           2         731066100 ns/op        82059248 B/op       1005 allocs/op
PASS
ok      go-r-bootstrap-median/go        4.725s
```

Interpretation:

| Metric | Result | Interpretation |
|---|---:|---|
| Runtime | `731066100 ns/op` | Approximately 0.731 seconds per operation |
| Memory | `82059248 B/op` | Approximately 82.06 MB allocated per operation |
| Allocations | `1005 allocs/op` | Approximately 1,005 allocations per operation |

The profiling run was slightly slower than the regular benchmark because CPU and memory profiling add measurement overhead.

Inspect CPU profile:

```bash
go tool pprof cpu.out
```

At the `pprof` prompt:

```text
top
quit
```

Inspect memory profile:

```bash
go tool pprof mem.out
```

At the `pprof` prompt:

```text
top
quit
```

The primary performance cost in this bootstrap median implementation is sorting. Each bootstrap sample must be ordered before the median can be computed. This makes sorting the most likely CPU bottleneck. Memory usage was controlled by preallocating slices for bootstrap samples and bootstrap medians.

---

## Logging

The Go application writes log output to:

```text
logs/go_run.log
```

The log records the distribution name, sample size, number of bootstrap samples, bootstrap standard error estimate, runtime, and memory use.

Example log message format:

```text
Distribution=Normal n=10000 B=1000 SE_Median=0.127321 Runtime=0.715943 MemoryMB=78.2391
```

Logging helps document each run and supports reproducibility when comparing R and Go results.

---

## Performance Improvements in Go

Several steps were used to improve the Go implementation:

1. **Preallocated slices**  
   The bootstrap medians slice and bootstrap sample slice were preallocated to reduce repeated allocation.

2. **Reusable bootstrap sample buffer**  
   A sample buffer was reused inside the bootstrap loop instead of creating unnecessary temporary structures.

3. **Small, testable functions**  
   CSV reading, median calculation, standard deviation, and bootstrap estimation were separated into focused functions.

4. **Benchmarking with memory reporting**  
   The `-benchmem` flag was used to measure memory allocation and number of allocations per operation.

5. **CPU and memory profiling**  
   CPU and memory profiles were generated to identify bottlenecks and understand allocation behavior.

The largest remaining performance bottleneck is sorting each bootstrap sample to compute the median. A future improvement could use a selection algorithm instead of full sorting to find the median more efficiently.

---

## R vs. Go Performance Comparison

The R and Go implementations were run on the same three datasets. Each dataset contained 10,000 observations and used 1,000 bootstrap samples.

| Distribution | R SE Median | Go SE Median | R Time/sec | Go Time/sec | Go Memory/MB | Go Speedup | Estimated Cloud Savings |
|---|---:|---:|---:|---:|---:|---:|---:|
| Normal | 0.1217086 | 0.127321 | 0.83 | 0.715943 | 78.2391 | 1.16x | 13.7% |
| Positive Skew | 0.2951382 | 0.293111 | 0.82 | 0.651860 | 78.2164 | 1.26x | 20.5% |
| Negative Skew | 0.3421930 | 0.355764 | 0.81 | 0.649379 | 78.2161 | 1.25x | 19.8% |

Speedup was calculated as:

```text
Go speedup = R runtime / Go runtime
```

Estimated cloud savings were calculated as:

```text
Estimated cloud savings = ((R runtime - Go runtime) / R runtime) × 100
```

The Go implementation was faster than R in all three test cases. The estimated compute-time savings ranged from approximately 13.7% to 20.5%.

---

## Cloud Cost Analysis

For the infrastructure-as-a-service comparison, this project uses a general-purpose cloud virtual machine as the reference compute environment. A suitable example is an AWS EC2 general-purpose instance such as `t3.xlarge`, which provides 4 vCPUs and 16 GiB of memory.

The cloud-cost logic is based on compute time. If a workload runs for fewer seconds on the same virtual machine, then the compute portion of the cloud bill should fall proportionally, assuming storage, data transfer, and other service charges are not the limiting cost drivers.

Based on the measured runtimes:

| Distribution | R Time/sec | Go Time/sec | Estimated Compute-Time Savings |
|---|---:|---:|---:|
| Normal | 0.83 | 0.715943 | 13.7% |
| Positive Skew | 0.82 | 0.651860 | 20.5% |
| Negative Skew | 0.81 | 0.649379 | 19.8% |

The results suggest that moving this workload from R to Go could reduce compute-time costs by approximately **14% to 21%** for this benchmark. These savings are meaningful but moderate. Larger savings may be possible for larger datasets, more bootstrap samples, optimized median selection, or parallelized Go implementations.

---

## Recommendation to the Research Consultancy

The consultancy should **not fully replace R with Go**. R remains the stronger platform for exploratory statistical analysis, method discovery, data visualization, teaching, and rapid prototyping. CRAN provides mature statistical packages, including `boot` and `bootstrap`, that make R highly productive for research work.

However, Go is a strong candidate for **productionizing selected computer-intensive workloads** after the statistical method has already been validated in R. Bootstrap simulation is a good example because it involves repeated resampling operations and can become expensive when the dataset is large or the number of bootstrap replications is high.

Based on this project, Go produced comparable bootstrap standard error estimates and reduced runtime across all three distribution cases. The estimated compute-time cloud savings ranged from approximately 13.7% to 20.5%.

The recommended strategy is:

1. Use **R** for statistical research, model development, exploratory analysis, and validation.
2. Use **Go** for stable, repeated, production-scale simulation workloads where runtime and cloud cost matter.
3. Move workloads to Go only when benchmarks show meaningful runtime and memory benefits.
4. Consider additional Go optimization, including parallel bootstrap batches and faster median-selection algorithms, before using Go for very large production jobs.

In short, Go should be treated as a production acceleration tool, not a complete replacement for R.

---

## How to Run the Project

### 1. Clone the repository

```bash
git clone https://github.com/yourusername/go-r-bootstrap-median.git
cd go-r-bootstrap-median
```

### 2. Generate data

```bash
Rscript r/generate_data.R
```

### 3. Run the R implementation

```bash
Rscript r/run_bootstrap_median.R
```

### 4. Run the Go implementation

```bash
go run ./go
```

### 5. View Go results

```bash
cat results/go_results.csv
```

### 6. Run Go unit tests

```bash
go test ./go
```

### 7. Run Go benchmarks

```bash
go test ./go -bench=. -benchmem
```

### 8. Run Go profiling

```bash
go test ./go -bench=. -benchmem -cpuprofile cpu.out -memprofile mem.out
```

### 9. Inspect CPU profile

```bash
go tool pprof cpu.out
```

At the `pprof` prompt:

```text
top
quit
```

### 10. Inspect memory profile

```bash
go tool pprof mem.out
```

At the `pprof` prompt:

```text
top
quit
```

---

## Building the Executable

Build the Windows executable:

```bash
go build -o bootstrap_median.exe ./go
```

Run in Git Bash on Windows:

```bash
winpty ./bootstrap_median.exe
```

Expected output:

```text
Go bootstrap median analysis completed successfully.
```

Alternative PowerShell command:

```powershell
.\bootstrap_median.exe
```

If Git Bash returns `Permission denied`, use `winpty` or run the executable from PowerShell. On some Windows systems, OneDrive or Windows security may restrict direct execution of `.exe` files from synchronized folders.

---

## Assignment Deliverables

The final submission should include:

- Cloneable GitHub repository URL ending in `.git`
- Complete R code
- Complete Go code
- Input datasets
- R output results
- Go output results
- Unit tests
- Benchmark output
- CPU and memory profile files
- Logs
- Executable build instructions
- README documentation
- GenAI Tools section

Example submission URL format:

```text
https://github.com/yourusername/go-r-bootstrap-median.git
```

---

## GenAI Tools

ChatGPT was used as a programming and documentation assistant for this project. It helped interpret the assignment requirements, design the repository structure, outline the R and Go implementation strategy, draft testing and benchmarking commands, explain profiling output, calculate speedup and estimated cloud-computing savings, and prepare README documentation.

The final code, statistical results, benchmark interpretation, and recommendation were reviewed and validated by the project author before submission.

---

## References

Davison, A. C., and D. V. Hinkley. *Bootstrap Methods and Their Application*. Cambridge: Cambridge University Press, 1997.

Efron, Bradley, and Robert J. Tibshirani. *An Introduction to the Bootstrap*. New York: Chapman & Hall, 1993.

Gelman, Andrew, and Aki Vehtari. “What Are the Most Important Statistical Ideas of the Past 50 Years?” *Journal of the American Statistical Association* 116, no. 536 (2021): 2087–2097.

Go Authors. “Package testing.” *Go Documentation*. Accessed 2026. https://pkg.go.dev/testing.

Go Authors. “The Go Standard Library.” *Go Documentation*. Accessed 2026. https://pkg.go.dev/std.

R Core Team. “The Comprehensive R Archive Network.” Accessed 2026. https://cran.r-project.org/.

R Core Team. “boot: Bootstrap Functions.” CRAN. Accessed 2026. https://cran.r-project.org/web/packages/boot/index.html.

R Core Team. “bootstrap: Functions for the Book *An Introduction to the Bootstrap*.” CRAN. Accessed 2026. https://cran.r-project.org/web/packages/bootstrap/index.html.

Seehuhn, Dirk. “mt19937: Mersenne Twister Random Number Generator for Go.” GitHub. Accessed 2026. https://github.com/seehuhn/mt19937.
