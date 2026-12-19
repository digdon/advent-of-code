package day_25;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.math.BigInteger;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import java.util.stream.Collectors;

public class Day25 {

	/*
	 * This is an example of a multiplicative congruential generator.
	 * 
	 * Because every cell depends only on the previous one, the entire table is just a single 1D sequence folded into a 2D grid.
	 * However, that's not exactly relevant at first. Essentially, you can calculate the value at any position directly using modular
	 * exponentiation. This works because 33554393 is prime, so the multiplicative group of integers modulo 33554393 is cyclic,
	 * and thus every element can be expressed as a power of a single generator.
	 * 
	 * The next tricky bit is that we're given the row and column for the value we want. We need to apply triangle numbers to figure that
	 * out. The formula for the nth triangle number is n(n+1)/2, and the nth triangle number is the sum of the first n integers. 
	 * So, if we want to find the index of a cell at (row, col), we can use the formula: (row+col)*(row+col+1)/2 + col.
	 * 
	 * We're not done yet, though. The index turns out to be a huge number, and trying to work out 20151125*252533^index mod 33554393
	 * directly is not feasible. Instead, we can use modular exponentiation to compute this efficiently.
	 */
	public static final void main(String[] args) throws IOException {
        BufferedReader reader = new BufferedReader(new InputStreamReader(System.in));
        List<String> inputLines = reader.lines().collect(Collectors.toList());
        reader.close();

        Pattern pattern = Pattern.compile(".* row (\\d+), column (\\d+).*");
        Matcher matcher = pattern.matcher(inputLines.get(0));
        if (!matcher.matches()) {
			throw new IllegalArgumentException("Input line does not match expected format.");
		}
        
        int row = Integer.parseInt(matcher.group(1)) - 1; // Convert to 0-based index
        int col = Integer.parseInt(matcher.group(2)) - 1; // Convert to 0-based index
        int index = (row + col) * (row + col + 1) / 2 + col;
        BigInteger seed = BigInteger.valueOf(20151125);
        BigInteger multiplier = BigInteger.valueOf(252533);
        BigInteger modulus = BigInteger.valueOf(33554393);

        BigInteger value = seed
            .multiply(multiplier.modPow(BigInteger.valueOf(index), modulus))
            .mod(modulus);
        
        System.out.println("Part 1: " + value);
//        for (int row = 0; row < 6; row++) {
//			for (int col = 0; col < 6; col++) {
//				int index = (row + col) * (row + col + 1) / 2 + col;
//		        BigInteger value = seed
//	            .multiply(multiplier.modPow(BigInteger.valueOf(index), modulus))
//	            .mod(modulus);
//		        System.out.printf("Value at row %d, column %d: %d%n", row, col, value);
//			}
//		}
	}
}
