class Roomplan < Formula
  desc "Decide which students share a hotel room on a school trip"
  homepage "https://github.com/andxyz/roomplan"
  url "https://github.com/andxyz/roomplan/releases/download/v@VERSION@/roomplan_darwin_arm64.tar.gz"
  sha256 "@SHA256_ROOMPLAN@"
  license "MIT"

  depends_on arch: :arm64
  depends_on :macos

  resource "roomplan_web" do
    url "https://github.com/andxyz/roomplan/releases/download/v@VERSION@/roomplan_web_darwin_arm64.tar.gz"
    sha256 "@SHA256_ROOMPLAN_WEB@"
  end

  def install
    bin.install "roomplan"
    resource("roomplan_web").stage { bin.install "roomplan_web" }
    generate_completions_from_executable(bin/"roomplan", shell_parameter_format: :cobra)
  end

  def caveats
    <<~EOS
      To start Roomplan in your browser, type:
        roomplan_web
    EOS
  end

  test do
    (testpath/"plan.toml").write <<~TOML
      schema = 1
      name = "Test trip"
      month = "2027-01"
      seed = "k7m2xq"
      students = ["Avery", "Blake"]

      [[hotels]]
      name = "First hotel"

      [[hotels.rooms]]
      size = 2
      count = 1
    TOML
    assert_match(/Room 1 \(2\) +Avery, Blake/, shell_output("#{bin}/roomplan solve plan.toml --no-history"))

    port = free_port
    pid = spawn bin/"roomplan_web", "--no-open", "--port", port.to_s, "--db", testpath/"roomplan.db"
    begin
      get = "curl --silent --retry 5 --retry-connrefused http://127.0.0.1:#{port}"
      assert_match "roomplan v#{version}", shell_output("#{get}/api/version")
      assert_match "/_app/immutable/", shell_output("#{get}/")
    ensure
      Process.kill "TERM", pid
      Process.wait pid
    end
  end
end
