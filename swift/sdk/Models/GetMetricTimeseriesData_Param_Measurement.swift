import Foundation

public enum GetMetricTimeseriesData_Param_Measurement: String, Codable {
    case _95th = "95th"
    case median = "median"
    case avg = "avg"
    case count = "count"
    case sum = "sum"
}
