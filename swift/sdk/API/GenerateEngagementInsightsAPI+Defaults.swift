import Foundation

public extension GenerateEngagementInsightsAPI {
    /// POST /robots/v0/jobs/generate-engagement-insights
    func createGenerateEngagementInsightsJob(
        body: CreateGenerateEngagementInsightsJobRequest
    ) async throws -> GenerateEngagementInsightsJobResponse {
        return try await self.createGenerateEngagementInsightsJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/generate-engagement-insights
    func createGenerateEngagementInsightsJobWithResponse(
        body: CreateGenerateEngagementInsightsJobRequest
    ) async throws -> (GenerateEngagementInsightsJobResponse, HTTPURLResponse) {
        return try await self.createGenerateEngagementInsightsJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
    func getGenerateEngagementInsightsJob(
        JOBID: String
    ) async throws -> GenerateEngagementInsightsJobResponse {
        return try await self.getGenerateEngagementInsightsJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
    func getGenerateEngagementInsightsJobWithResponse(
        JOBID: String
    ) async throws -> (GenerateEngagementInsightsJobResponse, HTTPURLResponse) {
        return try await self.getGenerateEngagementInsightsJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
