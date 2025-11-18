/**
 * @file DiskMonitoring.cpp
 * @brief Utility for monitoring disk usage on POSIX systems (Linux/Unix).
 *
 * This program checks the disk utilization of specified mount points against
 * configurable warning and critical thresholds and generates a log.
 * It also includes a function to simulate sending an email alert upon
 * crossing a critical threshold.
 *
 * @author Jorge Gomes
 * @date Created: November 12, 2025
 * @version 1.0.0
 *
 * Change History:
 * -----------------------------------------------------------------------------
 * Date        | Version | Author       | Description
 * -----------------------------------------------------------------------------
 * 2025-11-12  | 1.0.0   | Jorge Gomes  | Initial creation of disk monitoring utility.
 * -----------------------------------------------------------------------------
 */

#include <iostream>
#include <iomanip>
#include <vector>
#include <string>
#include <fstream>      // Required for file input/output (log file)
#include <sstream>      // Required for stringstream
#include <cstdlib>      // Required for system() for email simulation
#include <sys/statvfs.h> // POSIX standard for filesystem statistics
#include <ctime>        // Required for time functions (timestamp)
#include <algorithm>    // Required for std::swap
#include <cstdlib> // Required for getenv()

using namespace std;

// --- Configuration ---
const string RECIPIENT_EMAIL = "jorgeluisgomes@gmail.com";
const string MONITOR_LOG_FILE = "monitor.log";

// Default thresholds for use when values are missing in the config file.
const double DEFAULT_WARN_THRESHOLD = 85.0;
const double DEFAULT_CRITICAL_THRESHOLD = 90.0; 

/**
 * @brief Converts bytes to a human-readable string (e.g., GB, MB).
 * * @param bytes The size in bytes (uint64_t).
 * @return A formatted string (e.g., "1.2 GB").
 */
string BToHuman(uint64_t bytes) {
    const int unit = 1024;
    if (bytes < unit) {
        return to_string(bytes) + " B";
    }

    const char* units = "KMGTPE";
    int exp = 0;
    double size = (double)bytes;

    while (size >= unit && exp < 5) {
        size /= unit;
        exp++;
    }

    stringstream ss;
    ss << fixed << setprecision(1) << size << " " << units[exp] << "B";
    return ss.str();
}

/**
 * @brief Structure to hold disk usage information.
 */
struct DiskInfo {
    string path;
    uint64_t total;
    uint64_t used;
    uint64_t free;
    double usedPercent;
};

/**
 * @brief Structure to hold the filesystem path and its specific alert thresholds.
 */
struct MonitorConfig {
    string path;
    double warnThreshold;
    double criticalThreshold;
};

/**
 * @brief Reads a list of filesystem paths and their corresponding thresholds from a configuration file.
 * Expected format:
 * Line 1: <log_file_path>
 * Subsequent lines: <filesystem_path> <warn_percentage> <critical_percentage>
 * @param filename The name of the configuration file (e.g., paths.conf).
 * @param logFilePath Reference to a string to store the read log file path. <-- FIX 1: ADDED PARAMETER
 * @return A vector of MonitorConfig structures.
 */
vector<MonitorConfig> readPathsFromFile(const string& filename, string& logFilePath) {
    vector<MonitorConfig> configs;
    ifstream file(filename);
    string line;
    bool logPathRead = false;

    if (!file.is_open()) {
        cerr << "Warning: Could not open config file '" << filename << "'. Falling back to monitoring only '/' with default thresholds." << endl;
        logFilePath = "monitor.log"; // Default log path on fallback
        configs.push_back({"/", DEFAULT_WARN_THRESHOLD, DEFAULT_CRITICAL_THRESHOLD});
        return configs;
    }

    while (getline(file, line)) {
        if (!line.empty() && line[0] != '#') { // Ignore empty lines and comments
            stringstream ss(line);
            
            if (!logPathRead) {
                // Task 1: Read the Log File Path from the first valid line
                ss >> logFilePath;
                if (logFilePath.empty()) {
                    cerr << "Warning: Log file path not found in config. Using default 'monitor.log'." << endl;
                    logFilePath = "monitor.log";
                }
                logPathRead = true;
                continue; // Move to the next line to read paths
            }

            // Task 2: Read Filesystem Paths and Thresholds
            string path;
            double warnThreshold;
            double criticalThreshold;

            // 1. Try to read the path
            if (ss >> path) {
                // 2. Try to read the warn threshold. If it fails, use the default.
                if (!(ss >> warnThreshold)) {
                    warnThreshold = DEFAULT_WARN_THRESHOLD;
                    cerr << "Warning: No valid WARN threshold found for '" << path << "'. Using default: " << DEFAULT_WARN_THRESHOLD << "%." << endl;
                }

                // 3. Try to read the critical threshold. If it fails, use the default.
                if (!(ss >> criticalThreshold)) {
                    criticalThreshold = DEFAULT_CRITICAL_THRESHOLD;
                    cerr << "Warning: No valid CRITICAL threshold found for '" << path << "'. Using default: " << DEFAULT_CRITICAL_THRESHOLD << "%." << endl;
                }

                // Simple validation: Ensure warn threshold is not higher than critical threshold
                if (warnThreshold > criticalThreshold) {
                    cerr << "Warning: WARN threshold (" << warnThreshold << ") is higher than CRITICAL threshold (" << criticalThreshold << ") for '" << path << "'. Swapping values for safety." << endl;
                    swap(warnThreshold, criticalThreshold);
                }

                configs.push_back({path, warnThreshold, criticalThreshold});
            }
        }
    }

    // Check if the file was opened but contained no valid configurations
    if (configs.empty()) {
        cerr << "Warning: Config file '" << filename << "' is empty or invalid. Falling back to monitoring only '/' with default thresholds." << endl;
        configs.push_back({"/", DEFAULT_WARN_THRESHOLD, DEFAULT_CRITICAL_THRESHOLD});
    }
    
    // Fallback if file was opened but log path wasn't found (e.g., only comments)
    if (!logPathRead) {
        cerr << "Warning: Log file path not found in config. Using default 'monitor.log'." << endl;
        logFilePath = "monitor.log";
    }

    return configs;
}

/**
 * @brief Fetches the disk usage statistics for the given path using statvfs.
 * * @param path The filesystem path to check (e.g., "/").
 * @return A DiskInfo structure containing usage data.
 */
DiskInfo getDiskUsage(const string& path) {
    struct statvfs stat;
    DiskInfo info = {path, 0, 0, 0, 0.0};

    // statvfs performs the system call to get file system statistics.
    if (statvfs(path.c_str(), &stat) != 0) {
        cerr << "Error: Failed to get fs stats for " << path << endl;
        return info;
    }

    // Calculate statistics using the block size and block counts.
    uint64_t blockSize = stat.f_frsize; // Preferred block size
    
    info.total = stat.f_blocks * blockSize;
    info.free = stat.f_bavail * blockSize; // Available non-privileged blocks
    info.used = info.total - info.free;
    
    if (info.total > 0) {
        info.usedPercent = (double)info.used / (double)info.total * 100.0;
    }

    return info;
}

/**
 * @brief Sends an email alert (simulated and actual system call) when disk usage exceeds the threshold.
 * @param path The path of the filesystem.
 * @param usage The usage percentage that triggered the alert.
 * @param criticalThreshold The specific critical threshold that was passed.
 */
void sendEmailAlert(const string& path, double usage, double criticalThreshold) {
    string subject = "CRITICAL ALERT: Filesystem " + path + " is HIGHLY FULL!";

    stringstream body;
    body << "The filesystem " << path << " has reached " 
         << fixed << setprecision(2) << usage << "% usage." << endl
         << "Critical Threshold is " << criticalThreshold << "%." << endl
         << "Action required to free space.";

    // --- REAL EMAIL SENDING LOGIC ---
    string command = "echo \"" + body.str() + "\" | mail -s \"" + subject + "\" " + RECIPIENT_EMAIL;
    int mail_status = system(command.c_str());

    // --- LOGGING/SIMULATION OUTPUT ---
    cerr << "\n****************************************" << endl;
    cerr << "        *** ALERT TRIGGERED ***" << endl;
    cerr << "****************************************" << endl;
    cerr << "TO: " << RECIPIENT_EMAIL << endl;
    cerr << "SUBJECT: " << subject << endl;
    cerr << "BODY:" << endl << body.str() << endl;
    cerr << "Email Command Status: " << mail_status << endl; // Show status
    cerr << "****************************************\n" << endl;
}

/**
 * @brief Generates a log entry and appends it to the monitor log file.
 * NOTE: The MONITOR_LOG_FILE constant is now replaced by a function parameter.
 * @param logFilePath The path to the monitor log file.
 * @param info Disk usage information.
 * @param warnThreshold The warning threshold set for this path.
 * @param criticalThreshold The critical threshold set for this path.
 */
void logMonitorStatus(const string& logFilePath, const DiskInfo& info, double warnThreshold, double criticalThreshold) {
    // Determine current time
    time_t now = time(0);
    tm* ltm = localtime(&now);

    // Format timestamp: YYYY-MM-DD HH:MM:SS
    char timestamp_buf[80];
    strftime(timestamp_buf, sizeof(timestamp_buf), "%Y-%m-%d %H:%M:%S %z", ltm);
    string timestamp(timestamp_buf);

    // Determine status based on thresholds
    string status;
    if (info.usedPercent >= criticalThreshold) {
        status = "[CRITICAL]";
    } else if (info.usedPercent >= warnThreshold) {
        status = "[WARN]";
    } else {
        status = "[NORMAL]";
    }

    // Format the full log line
    stringstream log_line;
    log_line << timestamp << " " << status << " Filesystem: " << "[" << info.path << "]"
             << " Usage: " << fixed << setprecision(2) << info.usedPercent
             << "%" << endl;

    // Append to the log file using the dynamic logFilePath
    ofstream logfile(logFilePath, ios::app); // ios::app ensures appending
    if (logfile.is_open()) {
        if (status != "[NORMAL]") {
                logfile << log_line.str();
                logfile.close();
        }
    } else {
        cerr << "Error: Could not open log file for writing: " << logFilePath << endl;
    }
}

/**
 * @brief Prints the disk usage information in a formatted table.
 * * @param info The DiskInfo data to print.
 */
void printDiskInfo(const DiskInfo& info) {
    cout << left << setw(15) << info.path
         << setw(10) << BToHuman(info.total)
         << setw(10) << BToHuman(info.used)
         << setw(10) << BToHuman(info.free)
         << setw(8) << fixed << setprecision(2) << info.usedPercent << "%"
         << endl;
}

int main(int argc, char* argv[]) {
    // Define the name of the configuration file.
    string pathConfigFile;
    string default_path = "/DiskMonitoring/config/paths.conf"; // Only the non-home part

    if (argc > 1) {
        // Option A: Use argument if provided
        pathConfigFile = argv[1];
        cout << "Usando arquivo de configuracao: " << pathConfigFile << endl;
    } else {
        // Option B: Construct default path using $HOME environment variable
        const char* home_dir = std::getenv("HOME");

        if (home_dir != nullptr) {
            // Correctly build the absolute path: $HOME + /DiskMonitoring/conf/paths.conf
            pathConfigFile = string(home_dir) + default_path;
        } else {
            // Fallback if HOME is not set (highly unlikely on Linux)
            pathConfigFile = "/home/jorge" + default_path;
        }

        cerr << "Aviso: Nenhum argumento fornecido. Usando caminho padrao: " << pathConfigFile << endl;
    }

    // Declare the variable to hold the log file path
    string monitorLogFile; // <-- FIX 2: DECLARED log file path variable

    // Read paths and their thresholds from the file.
    vector<MonitorConfig> configs = readPathsFromFile(pathConfigFile, monitorLogFile);

    // Print Header
    cout << "Filesystem Monitor" << endl;
    cout << "Log File Destination: " << monitorLogFile << endl; // Display the path
    cout << "---------------------------------------------------------" << endl;
    cout << left << setw(15) << "Filesystem"
         << setw(10) << "Total"
         << setw(10) << "Used"
         << setw(10) << "Free"
         << setw(8) << "Use%"
         << endl;
    cout << "---------------------------------------------------------" << endl;

    // Process all paths
    for (const auto& config : configs) {
        DiskInfo info = getDiskUsage(config.path);
        if (info.total > 0) {
            printDiskInfo(info);

            // Critical check for email alert
            if (info.usedPercent >= config.criticalThreshold) {
                sendEmailAlert(config.path, info.usedPercent, config.criticalThreshold);
            }

            // FIX 4: PASSED monitorLogFile to logMonitorStatus
            logMonitorStatus(monitorLogFile, info, config.warnThreshold, config.criticalThreshold);
        } else {
            // Note: Error message is printed inside getDiskUsage.
        }
    }

    cout << "---------------------------------------------------------" << endl;

    return 0;
}
