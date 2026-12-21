# es-query-builder [![GoDoc][doc-img]][doc] [![Release][release-img]][release] [![Build Status][ci-img]][ci] [![Coverage Status][cov-img]][cov] [![OpenSSF Scorecard][scorecard-img]][scorecard] [![OpenSSF Best Practices][opensff-badge-img]][opensff-badge]

A simple, user-friendly, and streamlined library for programmatically building Elasticsearch DSL queries in Go, designed
for low overhead and minimal memory usage.

## Install
With [Go's module support](https://go.dev/wiki/Modules#how-to-use-modules), `go [build|run|test]` automatically fetches the necessary dependencies when you add the import in your code:

```sh
import "github.com/Trendyol/es-query-builder"
```

Alternatively, use `go get`:

```sh
go get -u github.com/Trendyol/es-query-builder
```

### Example
```json
{
  "query": {
    "bool": {
      "must": [
        {
          "term": {
            "author": "George Orwell"
          }
        }
      ],
      "must_not": [
        {
          "terms": {
            "genre": [
              "Fantasy",
              "Science Fiction"
            ]
          }
        },
        {
          "exists": {
            "field": "out_of_print"
          }
        }
      ],
      "should": [
        {
          "terms": {
            "title": [
              "1984",
              "Animal Farm"
            ]
          }
        }
      ]
    }
  },
  "aggs": {
    "genres_count": {
      "terms": {
        "field": "genre"
      }
    },
    "authors_and_genres": {
      "terms": {
        "field": "author"
      },
      "aggs": {
        "genres": {
          "terms": {
            "field": "genre"
          }
        }
      }
    }
  }
}
```

### With es-query-builder

```go
query := es.NewQuery(
    es.Bool().
        Must(
            es.Term("author", "George Orwell"),
        ).
        MustNot(
            es.Terms("genre", "Fantasy", "Science Fiction"),
            es.Exists("out_of_print"),
        ).
        Should(
            es.Terms("title", "1984", "Animal Farm"),
        )).
	Aggs(
            es.Agg("genres_count", es.TermsAgg("genre")), 
            es.Agg("authors_and_genres", es.TermsAgg("author").
                Aggs(es.Agg("genres", es.TermsAgg("genre"))),
            ),
        )
```

### With vanilla Go

```go
query := map[string]interface{}{
  "query": map[string]interface{}{
    "bool": map[string]interface{}{
      "must": []map[string]interface{}{
        {
          "term": map[string]interface{}{
            "author": "George Orwell",
          },
        },
      },
      "must_not": []map[string]interface{}{
        {
          "terms": map[string]interface{}{
            "genre": []string{
              "Fantasy",
              "Science Fiction",
            },
          },
        },
        {
          "exists": map[string]interface{}{
            "field": "out_of_print",
          },
        },
      },
      "should": []map[string]interface{}{
        {
          "terms": map[string]interface{}{
            "title": []string{
              "1984",
              "Animal Farm",
            },
          },
        },
      },
    },
  },
  "aggs": map[string]interface{}{
    "genres_count": map[string]interface{}{
      "terms": map[string]interface{}{
        "field": "genre",
      },
    },
    "authors_and_genres": map[string]interface{}{
      "terms": map[string]interface{}{
        "field": "author",
      },
      "aggs": map[string]interface{}{
        "genres": map[string]interface{}{
          "terms": map[string]interface{}{
            "field": "genre",
          },
        },
      },
    },
  },
}
```



# Benchmarks

You can check and run [benchmarks](./benchmarks) on your machine.

### ARM64

- **Device**: MacBook Pro (Mac17,8)
- **OS**: macOS 26.7.3
- **CPU**: Apple M5 Pro 18 Core
- **Arch**: ARM64
- **Memory**: 48GB LPDDR5
- **Go Version**: go1.27.3
- **es-query-builder Version**: v1.3.2
- **Benchmark Date**: 21/12/2026

![arm64 combined](./benchmarks/results/combined.png)

<details>
  <summary><b>ARM64 Detailed Benchmark Results</b></summary>

![arm64 simple](./benchmarks/results/simple.png)

- **es-query-builder** is **34.0%** less efficient than **vanilla Go**.
- **[aquasecurity/esquery](https://github.com/aquasecurity/esquery)** is **78.8%** less efficient than **es-query-builder**.
- **[defensestation/osquery](https://github.com/defensestation/osquery)** is **85.5%** less efficient than **es-query-builder**.

Benchmark test file at [simple query benchmark](../../../benchmarks/simple_benchmark_test.go)

---

![arm64 intermediate](./benchmarks/results/intermediate.png)

- **es-query-builder** is **18.2%** less efficient than **vanilla Go**.
- **[aquasecurity/esquery](https://github.com/aquasecurity/esquery)** is **73.2%** less efficient than **es-query-builder**.
- **[defensestation/osquery](https://github.com/defensestation/osquery)** is **78.6%** less efficient than **es-query-builder**.

Benchmark test file at [intermediate query benchmark](../../../benchmarks/intermediate_benchmark_test.go)

---

![arm64 complex](./benchmarks/results/complex.png)

- **es-query-builder** is **25.6%** less efficient than **vanilla Go**.
- **[aquasecurity/esquery](https://github.com/aquasecurity/esquery)** is **69.8%** less efficient than **es-query-builder**.
- **[defensestation/osquery](https://github.com/defensestation/osquery)** is **75.8%** less efficient than **es-query-builder**.

Benchmark test file at [complex query benchmark](../../../benchmarks/complex_benchmark_test.go)

---

![arm64 mixed](./benchmarks/results/mixed.png)

- **es-query-builder** is **9.3%** less efficient than **vanilla Go**.
- **[aquasecurity/esquery](https://github.com/aquasecurity/esquery)** is **56.5%** less efficient than **es-query-builder**.
- **[defensestation/osquery](https://github.com/defensestation/osquery)** is **62.4%** less efficient than **es-query-builder**.

Benchmark test file at [mixed query benchmark](../../../benchmarks/mixed_benchmark_test.go)

---

![arm64 conditional](./benchmarks/results/conditional.png)

- **es-query-builder** is **25.6%** less efficient than **vanilla Go**.
- **[aquasecurity/esquery](https://github.com/aquasecurity/esquery)** is **69.1%** less efficient than **es-query-builder**.
- **[defensestation/osquery](https://github.com/defensestation/osquery)** is **72.6%** less efficient than **es-query-builder**.

Benchmark test file at [conditional query benchmark](../../../benchmarks/conditional_benchmark_test.go)

---

![arm64 multi filter](./benchmarks/results/multi_filter.png)

- **es-query-builder** is **24.5%** less efficient than **vanilla Go**.
- **[aquasecurity/esquery](https://github.com/aquasecurity/esquery)** is **70.0%** less efficient than **es-query-builder**.
- **[defensestation/osquery](https://github.com/defensestation/osquery)** is **73.6%** less efficient than **es-query-builder**.

Benchmark test file at [multi filter query benchmark](../../../benchmarks/multi_filter_benchmark_test.go)

---

![arm64 aggs](./benchmarks/results/aggs.png)

- **es-query-builder** is **21.2%** less efficient than **vanilla Go**.
- **[aquasecurity/esquery](https://github.com/aquasecurity/esquery)** is **63.6%** less efficient than **es-query-builder**.
- **[defensestation/osquery](https://github.com/defensestation/osquery)** is **66.6%** less efficient than **es-query-builder**.

Benchmark test file at [aggs query benchmark](../../../benchmarks/aggs_benchmark_test.go)

---

### MacBook M5 Pro 80 Core Benchmark Result Table 
| Benchmark Name | vanilla go score | vanilla go ns/op | aquasecurity/esquery score | aquasecurity/esquery ns/op | defensestation/osquery score | defensestation/osquery ns/op | es-query-builder score | es-query-builder ns/op |
|---|---|---|---|---|---|---|---|---|
| simple | 10.797.399 | 333 | 1.523.566 | 2.439 | 1.000.000 | 3.051 | 7.135.074 | 504 |
| simple | 10.716.790 | 337 | 1.495.624 | 2.414 | 1.000.000 | 3.100 | 7.117.070 | 506 |
| simple | 10.921.587 | 333 | 1.526.091 | 2.356 | 1.000.000 | 3.000 | 7.150.402 | 501 |
| simple | 10.950.181 | 330 | 1.519.267 | 2.386 | 1.000.000 | 3.010 | 7.197.618 | 500 |
| simple | 10.755.273 | 330 | 1.522.995 | 2.355 | 1.203.090 | 3.013 | 7.160.078 | 500 |
| simple avg | 10.828.246 | 333 | 1.517.509 | 2.390 | 1.040.618 | 3.035 | 7.152.048 | 502 |
| simple median | 10.797.399 | 333 | 1.522.995 | 2.386 | 1.000.000 | 3.013 | 7.150.402 | 501 |
| simple stddev | 102.810 | 3 | 12.475 | 37 | 90.825 | 41 | 30.230 | 3 |
|  |  |  |  |  |  |  |  |  |
| intermediate | 3.171.477 | 1.160 | 675.003 | 5.228 | 547.543 | 6.603 | 2.552.330 | 1.402 |
| intermediate | 3.084.550 | 1.142 | 689.076 | 5.231 | 546.114 | 6.591 | 2.551.910 | 1.427 |
| intermediate | 3.087.379 | 1.163 | 675.712 | 5.244 | 543.390 | 6.659 | 2.553.160 | 1.415 |
| intermediate | 3.089.100 | 1.169 | 684.896 | 5.219 | 547.390 | 6.667 | 2.525.618 | 1.428 |
| intermediate | 3.148.024 | 1.152 | 685.522 | 5.223 | 542.595 | 6.632 | 2.561.959 | 1.407 |
| intermediate avg | 3.116.106 | 1.157 | 682.042 | 5.229 | 545.406 | 6.630 | 2.548.995 | 1.416 |
| intermediate median | 3.089.100 | 1.160 | 684.896 | 5.228 | 546.114 | 6.632 | 2.552.330 | 1.415 |
| intermediate stddev | 40.728 | 10 | 6.312 | 10 | 2.290 | 33 | 13.707 | 12 |
|  |  |  |  |  |  |  |  |  |
| complex | 1.666.978 | 2.134 | 379.443 | 9.473 | 304.456 | 11.822 | 1.253.470 | 2.876 |
| complex | 1.692.771 | 2.154 | 375.724 | 9.531 | 302.239 | 11.900 | 1.247.134 | 2.892 |
| complex | 1.691.023 | 2.150 | 376.952 | 9.540 | 302.265 | 11.842 | 1.255.934 | 2.874 |
| complex | 1.681.314 | 2.136 | 377.679 | 9.526 | 303.163 | 11.779 | 1.248.858 | 2.888 |
| complex | 1.667.461 | 2.154 | 376.192 | 9.516 | 303.136 | 11.834 | 1.246.047 | 2.916 |
| complex avg | 1.679.909 | 2.146 | 377.198 | 9.517 | 303.052 | 11.835 | 1.250.289 | 2.889 |
| complex median | 1.681.314 | 2.150 | 376.952 | 9.526 | 303.136 | 11.834 | 1.248.858 | 2.888 |
| complex stddev | 12.380 | 10 | 1.459 | 26 | 904 | 44 | 4.242 | 17 |
|  |  |  |  |  |  |  |  |  |
| mixed | 2.303.097 | 1.572 | 902.263 | 3.941 | 779.281 | 4.588 | 2.071.009 | 1.732 |
| mixed | 2.314.381 | 1.564 | 906.126 | 3.935 | 783.902 | 4.585 | 2.083.922 | 1.735 |
| mixed | 2.288.332 | 1.574 | 915.738 | 3.934 | 790.248 | 4.606 | 2.088.720 | 1.715 |
| mixed | 2.278.515 | 1.567 | 890.954 | 3.946 | 780.991 | 4.596 | 2.078.259 | 1.722 |
| mixed | 2.287.052 | 1.567 | 910.114 | 3.943 | 780.727 | 4.615 | 2.079.685 | 1.733 |
| mixed avg | 2.294.275 | 1.569 | 905.039 | 3.940 | 783.030 | 4.598 | 2.080.319 | 1.727 |
| mixed median | 2.288.332 | 1.567 | 906.126 | 3.941 | 780.991 | 4.596 | 2.079.685 | 1.732 |
| mixed stddev | 14.300 | 4 | 9.321 | 5 | 4.370 | 13 | 6.612 | 9 |
|  |  |  |  |  |  |  |  |  |
| conditional | 2.926.314 | 1.236 | 677.654 | 5.308 | 602.332 | 6.014 | 2.165.392 | 1.642 |
| conditional | 2.910.524 | 1.240 | 669.058 | 5.325 | 603.128 | 6.013 | 2.175.422 | 1.643 |
| conditional | 2.907.968 | 1.258 | 668.700 | 5.341 | 592.734 | 6.082 | 2.192.608 | 1.646 |
| conditional | 2.978.032 | 1.233 | 674.986 | 5.334 | 594.914 | 6.106 | 2.179.945 | 1.645 |
| conditional | 2.915.184 | 1.239 | 671.073 | 5.343 | 595.081 | 6.039 | 2.174.817 | 1.656 |
| conditional avg | 2.927.604 | 1.241 | 672.294 | 5.330 | 597.638 | 6.051 | 2.177.637 | 1.646 |
| conditional median | 2.915.184 | 1.239 | 671.073 | 5.334 | 595.081 | 6.039 | 2.175.422 | 1.645 |
| conditional stddev | 29.053 | 10 | 3.901 | 14 | 4.748 | 42 | 9.903 | 6 |
|  |  |  |  |  |  |  |  |  |
| aggs | 1.662.123 | 2.169 | 477.382 | 7.479 | 435.259 | 8.256 | 1.308.067 | 2.758 |
| aggs | 1.679.020 | 2.143 | 471.794 | 7.490 | 438.132 | 8.195 | 1.319.271 | 2.728 |
| aggs | 1.684.986 | 2.134 | 482.380 | 7.382 | 445.120 | 8.094 | 1.333.562 | 2.708 |
| aggs | 1.674.307 | 2.129 | 486.490 | 7.402 | 440.714 | 8.140 | 1.315.905 | 2.724 |
| aggs | 1.686.066 | 2.123 | 486.080 | 7.574 | 445.225 | 8.097 | 1.329.319 | 2.711 |
| aggs avg | 1.677.300 | 2.140 | 480.825 | 7.465 | 440.890 | 8.156 | 1.321.225 | 2.726 |
| aggs median | 1.679.020 | 2.134 | 482.380 | 7.479 | 440.714 | 8.140 | 1.319.271 | 2.724 |
| aggs stddev | 9.723 | 18 | 6.236 | 77 | 4.360 | 69 | 10.283 | 20 |
|  |  |  |  |  |  |  |  |  |
| multifilter | 2.974.268 | 1.225 | 676.704 | 5.293 | 603.034 | 5.968 | 2.240.673 | 1.609 |
| multifilter | 2.977.534 | 1.229 | 668.674 | 5.349 | 569.224 | 6.003 | 2.228.964 | 1.618 |
| multifilter | 2.977.958 | 1.229 | 666.994 | 5.395 | 590.094 | 6.109 | 2.229.231 | 1.617 |
| multifilter | 2.938.321 | 1.229 | 675.789 | 5.352 | 594.789 | 6.033 | 2.230.029 | 1.622 |
| multifilter | 2.938.106 | 1.222 | 667.052 | 5.413 | 588.006 | 6.152 | 2.244.162 | 1.612 |
| multifilter avg | 2.961.237 | 1.227 | 671.043 | 5.360 | 589.029 | 6.053 | 2.234.612 | 1.616 |
| multifilter median | 2.974.268 | 1.229 | 668.674 | 5.352 | 590.094 | 6.033 | 2.230.029 | 1.617 |
| multifilter stddev | 21.066 | 3 | 4.809 | 47 | 12.487 | 76 | 7.242 | 5 |
|  |  |  |  |  |  |  |  |  |

</details>


# Want to Contribute?

<details>
  <summary><b>Join Us</b></summary>
  <img src="https://github.com/user-attachments/assets/34bb6fc2-237b-49df-bae9-8ce2b14096ca" width="400px" alt="join us"/>
</details>

###  Contribute to Our Project

Want to help out? Awesome! Here’s how you can contribute:

1. **Report Issues:** Got a suggestion, recommendation, or found a bug? Head over to the [Issues](https://github.com/Trendyol/es-query-builder/issues) section and let us know.

2. **Make Changes:** Want to improve the code?
   - Fork the repo
   - Create a new branch
   - Make your changes
   - Open a Pull Request (PR)

We’re excited to see your contributions. Thanks for helping make this project better!

# License

MIT - Please check the [LICENSE](./LICENSE) file for full text.

[doc-img]: https://godoc.org/github.com/Trendyol/es-query-builder?status.svg

[doc]: https://godoc.org/github.com/Trendyol/es-query-builder

[release]: https://github.com/Trendyol/es-query-builder/releases

[release-img]: https://img.shields.io/github/v/release/Trendyol/es-query-builder.svg

[cov-img]: https://codecov.io/gh/Trendyol/es-query-builder/branch/main/graph/badge.svg

[cov]: https://codecov.io/gh/Trendyol/es-query-builder

[ci-img]: https://github.com/Trendyol/es-query-builder/actions/workflows/build-test.yml/badge.svg

[ci]: https://github.com/Trendyol/es-query-builder/actions/workflows/build-test.yml

[scorecard]: https://scorecard.dev/viewer/?uri=github.com/Trendyol/es-query-builder

[scorecard-img]: https://api.scorecard.dev/projects/github.com/Trendyol/es-query-builder/badge

[opensff-badge]: https://www.bestpractices.dev/projects/11879

[opensff-badge-img]: https://www.bestpractices.dev/projects/11879/badge
