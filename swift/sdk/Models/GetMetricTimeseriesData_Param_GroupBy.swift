import Foundation

public enum GetMetricTimeseriesData_Param_GroupBy: String, Codable {
    case minute = "minute"
    case tenMinutes = "ten_minutes"
    case hour = "hour"
    case day = "day"
}
