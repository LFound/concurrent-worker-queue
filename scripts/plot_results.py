import csv
import os
import matplotlib.pyplot as plt

RESULTS_FILE = "results/experiment_results.csv"


def main():
    os.makedirs("results", exist_ok=True)

    delays = []
    accepted = []
    rejected = []

    with open(RESULTS_FILE, "r") as csvfile:
        reader = csv.DictReader(csvfile)
        for row in reader:
            delays.append(int(row["submission_delay_ms"]))
            accepted.append(int(row["accepted"]))
            rejected.append(int(row["rejected"]))

    plt.figure()
    plt.plot(delays, accepted, marker="o")
    plt.xlabel("Submission Delay (ms)")
    plt.ylabel("Accepted Jobs")
    plt.title("Accepted Jobs vs Submission Delay")
    plt.tight_layout()
    plt.savefig("results/accepted_vs_delay.png")
    plt.close()

    plt.figure()
    plt.plot(delays, rejected, marker="o")
    plt.xlabel("Submission Delay (ms)")
    plt.ylabel("Rejected Jobs")
    plt.title("Rejected Jobs vs Submission Delay")
    plt.tight_layout()
    plt.savefig("results/rejected_vs_delay.png")
    plt.close()

    print("Saved plots:")
    print("- results/accepted_vs_delay.png")
    print("- results/rejected_vs_delay.png")


if __name__ == "__main__":
    main()
