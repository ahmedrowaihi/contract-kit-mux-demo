import Foundation

public protocol GenerateEngagementInsightsAPI {
    /// POST /robots/v0/jobs/generate-engagement-insights
    func createGenerateEngagementInsightsJob(
        body: CreateGenerateEngagementInsightsJobRequest,
        options: RequestOptions
    ) async throws -> GenerateEngagementInsightsJobResponse

    /// POST /robots/v0/jobs/generate-engagement-insights
    func createGenerateEngagementInsightsJobWithResponse(
        body: CreateGenerateEngagementInsightsJobRequest,
        options: RequestOptions
    ) async throws -> (GenerateEngagementInsightsJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
    func getGenerateEngagementInsightsJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> GenerateEngagementInsightsJobResponse

    /// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
    func getGenerateEngagementInsightsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (GenerateEngagementInsightsJobResponse, HTTPURLResponse)
}
